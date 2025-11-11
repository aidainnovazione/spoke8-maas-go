package tripmanager

import (
	"context"
	"fmt"
	"maas-go/internal/trip-manager/config"
	"maas-go/internal/trip-manager/controller"
	"maas-go/internal/trip-manager/proto/pb"
	"maas-go/internal/trip-manager/repository"
	"maas-go/internal/trip-manager/service"
	"maas-go/pkg/authz"
	"maas-go/pkg/dsrm"
	"maas-go/pkg/logger"
	notificationclient "maas-go/pkg/notification-client"
	"maas-go/pkg/otp"
	"maas-go/pkg/utils"
	"net"
	"net/http"
	"sync"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
)

type TripManager struct {
	version            string
	e                  *echo.Echo
	logger             logger.Logger
	repo               *repository.Queries
	grpcConn           *grpc.ClientConn
	tripController     *controller.TripController
	dsrmClient         *dsrm.DSRMClient
	otpClient          *otp.OTPClient
	notificationClient *notificationclient.NotificationClient
}

var once sync.Once

func InitTripManager(version string, e *echo.Echo, logger logger.Logger, repo *repository.Queries, dsrmClient *dsrm.DSRMClient, otpClient *otp.OTPClient, notificationClient *notificationclient.NotificationClient) *TripManager {
	tripService := service.NewTripService(repo, dsrmClient, otpClient, config.AppConfig.Service.DelayThreshold, notificationClient, logger)
	tripController := controller.NewTripController(tripService, logger)

	return &TripManager{
		version:        version,
		logger:         logger,
		e:              e,
		repo:           repo,
		tripController: tripController,
		dsrmClient:     dsrmClient,
		otpClient:      otpClient,
	}
}

func (tm *TripManager) Start() error {

	err := tm.startGrpc()
	if err != nil {
		return err
	}

	err = tm.connectToGrpcServer(context.Background())
	if err != nil {
		return err
	}

	tm.loadMiddlewares()

	tm.LoadRoutes()

	host := config.AppConfig.Service.Host
	port := config.AppConfig.Service.Port
	tm.logger.Infof("Starting server on %s:%d", host, port)
	return tm.e.Start(fmt.Sprintf("%s:%d", host, port))
}

func (tm *TripManager) startGrpc() error {
	once.Do(func() {
		grpcPort := config.AppConfig.Service.GrpcPort
		address := fmt.Sprintf("%s:%d", config.AppConfig.Service.Host, grpcPort)
		tm.logger.Infof("Starting gRPC server on %d", grpcPort)

		grpcServer := grpc.NewServer(
			grpc.UnaryInterceptor(authz.JWTAuthInterceptor(config.AppConfig.Authentication.SkipUrls,
				authz.JWTAuthInterceptorConfig{
					JwksUrl:       config.AppConfig.Authentication.JwksUrl,
					UsernameClaim: config.AppConfig.Authentication.UsernameClaim,
					RolesClaim:    config.AppConfig.Authentication.RolesClaim,
					TenantClaim:   config.AppConfig.Authentication.TenantClaim,
				},
				tm.logger)),
		)

		go func() {
			lis, err := net.Listen("tcp", address)
			if err != nil {
				return
			}

			reflection.Register(grpcServer)

			pb.RegisterTripServiceServer(grpcServer, tm.tripController)

			grpcServer.Serve(lis)
		}()
	})

	return nil
}

func (tm *TripManager) connectToGrpcServer(ctx context.Context) error {
	url := fmt.Sprintf("%s:%d", config.AppConfig.Service.Host, config.AppConfig.Service.GrpcPort)
	conn, err := grpc.NewClient(url, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	tm.grpcConn = conn

	return nil
}

func (tm *TripManager) loadMiddlewares() {

	tm.e.HideBanner = true
	tm.e.Use(
		middleware.Recover(),
	)
}

func (tm *TripManager) LoadRoutes() error {
	tm.e.GET("/swagger/*", echoSwagger.EchoWrapHandler(
		echoSwagger.DocExpansion("none"),
		echoSwagger.URL("/swagger/doc.json"),
	))

	tm.e.GET("/swagger/doc.json", func(c echo.Context) error {
		return c.File("assets/swagger/trip-manager.swagger.json")
	})

	tm.e.POST("/api/v2/notificaViaggiVariati", func(c echo.Context) error {
		var payload map[string]interface{}
		if err := c.Bind(&payload); err != nil {
			tm.logger.Errorf("Failed to parse notification request body: %v", err)
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		}

		if err := tm.tripController.HandleDsrmNotification(c.Request().Context(), payload); err != nil {
			tm.logger.Errorf("Failed to handle DSRM notification: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
		}

		tm.logger.Infof("DSRM notification processed successfully")
		return c.JSON(http.StatusOK, map[string]string{"message": "ok"})
	})

	marshaler := &runtime.JSONPb{}

	gwmux := runtime.NewServeMux(
		runtime.WithMarshalerOption("multipart/form-data", &utils.MultipartFormPb{
			Marshaler: marshaler,
		}),
		runtime.WithMetadata(func(ctx context.Context, r *http.Request) metadata.MD {
			md := make(map[string]string)

			if auth := r.Header.Get("Authorization"); auth != "" {
				md["authorization"] = auth
			}
			if path := r.URL.Path; path != "" {
				md["path"] = path
			}
			return metadata.New(md)
		}),
	)

	err := pb.RegisterTripServiceHandler(context.Background(), gwmux, tm.grpcConn)
	if err != nil {
		return fmt.Errorf("failed to register gRPC service: %w", err)
	}

	tm.e.Any("/*", echo.WrapHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gwmux.ServeHTTP(w, r)
	})))

	return nil
}
