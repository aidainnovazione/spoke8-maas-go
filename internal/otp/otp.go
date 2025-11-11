package otp

import (
	"context"
	"fmt"
	"maas-go/internal/otp/config"
	"maas-go/internal/otp/controller"
	"maas-go/internal/otp/proto/pb"
	"maas-go/internal/otp/repository"
	"maas-go/internal/otp/service"
	"maas-go/pkg/authz"
	"maas-go/pkg/k8s"
	"maas-go/pkg/logger"
	"maas-go/pkg/mqtt"
	"maas-go/pkg/utils"
	"net"
	"net/http"
	"sync"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/minio/minio-go/v7"
	echoSwagger "github.com/swaggo/echo-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
)

type OTPBuilder struct {
	version               string
	e                     *echo.Echo
	logger                logger.Logger
	repo                  *repository.Queries
	grpcConn              *grpc.ClientConn
	transitService        *service.TransitFeedService
	buildService          *service.BuildService
	InstanceService       *service.InstanceService
	TransitFeedController *controller.TransitFeedController
	BuildController       *controller.BuildController
	InstanceController    *controller.InstanceController
	minioClient           *minio.Client
	agentID               string
}

var once sync.Once

func InitOTPBuilder(version string, e *echo.Echo, logger logger.Logger, repo *repository.Queries, minioClient *minio.Client, publisher *mqtt.Client, agentID string, K8sConfig k8s.K8sConfig) *OTPBuilder {
	transitService := service.NewTransitFeedService(repo, minioClient, logger)
	buildService := service.NewBuildService(repo, publisher, logger, agentID)
	instanceService := service.NewInstanceService(repo, logger, publisher, agentID, K8sConfig, minioClient)
	transitFeedController := controller.NewTransitFeedController(transitService)
	buildController := controller.NewBuildController(buildService)
	instanceController := controller.NewInstanceController(instanceService)

	return &OTPBuilder{
		version:               version,
		logger:                logger,
		e:                     e,
		repo:                  repo,
		transitService:        transitService,
		buildService:          buildService,
		InstanceService:       instanceService,
		TransitFeedController: transitFeedController,
		BuildController:       buildController,
		InstanceController:    instanceController,
		minioClient:           minioClient,
		agentID:               agentID,
	}
}

func (m *OTPBuilder) Start() error {
	err := m.startGrpc()
	if err != nil {
		return fmt.Errorf("start gRPC failed: %w", err)
	}

	err = m.connectToGrpcServer(context.Background())
	if err != nil {
		return fmt.Errorf("connect to gRPC failed: %w", err)
	}

	m.loadMiddlewares()

	m.LoadRoutes()

	host := config.AppConfig.Service.Host
	port := config.AppConfig.Service.Port
	m.logger.Infof("Starting server on %s:%d", host, port)
	return m.e.Start(fmt.Sprintf("%s:%d", host, port))
}

func (m *OTPBuilder) startGrpc() error {
	once.Do(func() {
		port := config.AppConfig.Service.GrpcPort
		address := fmt.Sprintf("%s:%d", config.AppConfig.Service.Host, port)
		m.logger.Infof("Starting OTP gRPC server on %s", address)

		server := grpc.NewServer(
			grpc.MaxRecvMsgSize(1024*1024*1024*5), // 5 GB max
			grpc.MaxSendMsgSize(1024*1024*1024*5),
			grpc.UnaryInterceptor(authz.JWTAuthInterceptor(config.AppConfig.Authentication.SkipUrls, authz.JWTAuthInterceptorConfig{
				JwksUrl:       config.AppConfig.Authentication.JwksUrl,
				UsernameClaim: config.AppConfig.Authentication.UsernameClaim,
				TenantClaim:   config.AppConfig.Authentication.TenantClaim,
				RolesClaim:    config.AppConfig.Authentication.RolesClaim,
			}, m.logger)),
		)

		pb.RegisterTransitFeedServiceServer(server, m.TransitFeedController)
		pb.RegisterOTPBuilderServiceServer(server, m.BuildController)
		pb.RegisterInstanceServiceServer(server, m.InstanceController)
		reflection.Register(server)

		go func() {
			lis, err := net.Listen("tcp", address)
			if err != nil {
				m.logger.Errorf("Failed to listen: %v", err)
				return
			}
			if err := server.Serve(lis); err != nil {
				m.logger.Errorf("Failed to serve gRPC: %v", err)
			}
		}()
	})

	return nil
}

func (m *OTPBuilder) connectToGrpcServer(ctx context.Context) error {
	url := fmt.Sprintf("%s:%d", config.AppConfig.Service.Host, config.AppConfig.Service.GrpcPort)
	conn, err := grpc.NewClient(url, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	m.grpcConn = conn

	return nil
}

func (m *OTPBuilder) loadMiddlewares() {
	m.e.HideBanner = true
	m.e.Use(
		middleware.CORS(),
		middleware.Recover(),
	)
}

func (m *OTPBuilder) LoadRoutes() error {
	m.e.GET("/swagger/*", echoSwagger.EchoWrapHandler(
		echoSwagger.DocExpansion("none"),
		echoSwagger.URL("/swagger/doc.json"),
	))

	m.e.GET("/swagger/doc.json", func(c echo.Context) error {
		return c.File("assets/swagger/transit-feed.swagger.json")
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

	if err := pb.RegisterTransitFeedServiceHandler(context.Background(), gwmux, m.grpcConn); err != nil {
		return fmt.Errorf("failed to register TransitFeedService: %w", err)
	}
	if err := pb.RegisterOTPBuilderServiceHandler(context.Background(), gwmux, m.grpcConn); err != nil {
		return fmt.Errorf("failed to register OTPBuilderService: %w", err)
	}
	if err := pb.RegisterInstanceServiceHandler(context.Background(), gwmux, m.grpcConn); err != nil {
		return fmt.Errorf("failed to register InstanceService: %w", err)
	}

	// Route to handle dynamic proxying to running OTP instances
	group := m.e.Group("/otpbuilder")
	group.Any("/instance/:instanceName/*", m.InstanceController.RedirectToInstance)

	m.e.Any("/*", echo.WrapHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gwmux.ServeHTTP(w, r)
	})))

	return nil
}
