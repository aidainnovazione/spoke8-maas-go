package notificationmanager

import (
	"context"
	"fmt"
	"maas-go/internal/notification-manager/config"
	"maas-go/internal/notification-manager/controller"
	"maas-go/internal/notification-manager/proto/pb"
	"maas-go/internal/notification-manager/repository"
	"maas-go/internal/notification-manager/service"
	"maas-go/pkg/authz"
	"maas-go/pkg/logger"
	"maas-go/pkg/utils"
	"net"
	"net/http"
	"sync"

	"firebase.google.com/go/v4/messaging"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
)

type NotificationManager struct {
	version                string
	e                      *echo.Echo
	logger                 logger.Logger
	repo                   *repository.Queries
	grpcConn               *grpc.ClientConn
	fcmClient              *messaging.Client
	notificationController *controller.NotificationController
	userTokenController    *controller.UserTokenController
}

var once sync.Once

func InitNotificationManager(version string, e *echo.Echo, logger logger.Logger, repo *repository.Queries, fcmClient *messaging.Client) *NotificationManager {
	notificationService := service.NewNotificationService(repo, fcmClient)
	userTokenService := service.NewUserTokenService(repo)
	notificationController := controller.NewNotificationController(notificationService, logger)
	userTokenController := controller.NewUserTokenController(userTokenService, logger)
	return &NotificationManager{
		version:                version,
		logger:                 logger,
		e:                      e,
		repo:                   repo,
		fcmClient:              fcmClient,
		notificationController: notificationController,
		userTokenController:    userTokenController,
	}
}

func (nm *NotificationManager) Start() error {
	err := nm.startGrpc()
	if err != nil {
		return err
	}

	err = nm.connectToGrpcServer(context.Background())
	if err != nil {
		return err
	}

	nm.loadMiddlewares()

	nm.LoadRoutes()

	host := config.AppConfig.Service.Host
	port := config.AppConfig.Service.Port
	nm.logger.Infof("Starting server on %s:%d", host, port)
	return nm.e.Start(fmt.Sprintf("%s:%d", host, port))
}

func (nm *NotificationManager) startGrpc() error {
	once.Do(func() {
		grpcPort := config.AppConfig.Service.GrpcPort
		address := fmt.Sprintf("%s:%d", config.AppConfig.Service.Host, grpcPort)
		nm.logger.Infof("Starting gRPC server on %d", grpcPort)

		grpcServer := grpc.NewServer(
			grpc.UnaryInterceptor(authz.JWTAuthInterceptor(config.AppConfig.Authentication.SkipUrls,
				authz.JWTAuthInterceptorConfig{
					JwksUrl:       config.AppConfig.Authentication.JwksUrl,
					UsernameClaim: config.AppConfig.Authentication.UsernameClaim,
					RolesClaim:    config.AppConfig.Authentication.RolesClaim,
					TenantClaim:   config.AppConfig.Authentication.TenantClaim,
				},
				nm.logger)),
		)

		go func() {
			lis, err := net.Listen("tcp", address)
			if err != nil {
				return
			}

			reflection.Register(grpcServer)

			pb.RegisterNotificationServiceServer(grpcServer, nm.notificationController)
			pb.RegisterUserTokenServiceServer(grpcServer, nm.userTokenController)

			grpcServer.Serve(lis)
		}()
	})

	return nil
}

func (nm *NotificationManager) connectToGrpcServer(ctx context.Context) error {
	url := fmt.Sprintf("%s:%d", config.AppConfig.Service.Host, config.AppConfig.Service.GrpcPort)
	conn, err := grpc.NewClient(url, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	nm.grpcConn = conn

	return nil
}

func (nm *NotificationManager) loadMiddlewares() {

	nm.e.HideBanner = true
	nm.e.Use(
		middleware.Recover(),
	)
}

func (nm *NotificationManager) LoadRoutes() error {
	nm.e.GET("/swagger/*", echoSwagger.EchoWrapHandler(
		echoSwagger.DocExpansion("none"),
		echoSwagger.URL("/swagger/doc.json"),
	))

	nm.e.GET("/swagger/doc.json", func(c echo.Context) error {
		return c.File("assets/swagger/notification-manager.swagger.json")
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

	if err := pb.RegisterNotificationServiceHandler(context.Background(), gwmux, nm.grpcConn); err != nil {
		return fmt.Errorf("failed to register gRPC service: %w", err)
	}
	if err := pb.RegisterUserTokenServiceHandler(context.Background(), gwmux, nm.grpcConn); err != nil {
		return fmt.Errorf("failed to register gRPC service: %w", err)
	}

	nm.e.Any("/*", echo.WrapHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gwmux.ServeHTTP(w, r)
	})))

	return nil
}
