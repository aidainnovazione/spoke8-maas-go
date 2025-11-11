package otpbuilderagent

import (
	"context"
	"maas-go/internal/otp-builder-agent/controller"
	"maas-go/pkg/logger"
	"maas-go/pkg/mqtt"
	"maas-go/pkg/utils"
	"net/http"
	"sync"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/minio/minio-go/v7"
	echoSwagger "github.com/swaggo/echo-swagger"
	"google.golang.org/grpc/metadata"
)

type OTPBuilderAgent struct {
	version              string
	e                    *echo.Echo
	logger               logger.Logger
	otpBuilderController *controller.OtpBuilderController
	agentController      *controller.AgentController
	mqttClient           *mqtt.Client
	minioClient          *minio.Client
}

var once sync.Once

func InitOTPBuilderAgent(version string, e *echo.Echo, logger logger.Logger, mqttClient *mqtt.Client, minioClient *minio.Client, agentID string) *OTPBuilderAgent {
	otpBuilderController := controller.NewOtpBuilderController(logger, minioClient)
	agentController := controller.NewAgentController(mqttClient, logger, otpBuilderController, agentID)
	if err := agentController.SubscribeBuildTopic(); err != nil {
		logger.Fatalf("Failed to subscribe build topic: %v", err)
	}

	return &OTPBuilderAgent{
		version:              version,
		logger:               logger,
		e:                    e,
		mqttClient:           mqttClient,
		otpBuilderController: otpBuilderController,
		agentController:      agentController,
		minioClient:          minioClient,
	}
}

func (m *OTPBuilderAgent) Start() error {
	m.loadMiddlewares()

	m.LoadRoutes()

	m.logger.Infof("OTPBuilderAgent initialized (no HTTP server started)")
	select {}
}

func (m *OTPBuilderAgent) loadMiddlewares() {
	m.e.HideBanner = true
	m.e.Use(
		middleware.CORS(),
		middleware.Recover(),
	)
}

func (m *OTPBuilderAgent) LoadRoutes() error {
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

	m.e.Any("/*", echo.WrapHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gwmux.ServeHTTP(w, r)
	})))

	return nil
}
