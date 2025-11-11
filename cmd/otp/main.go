package main

import (
	"context"
	"log"
	"maas-go/internal/otp"
	"maas-go/internal/otp/config"
	"maas-go/internal/otp/repository"
	"maas-go/pkg/configloader"
	"maas-go/pkg/logger"
	"maas-go/pkg/mqtt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Version is the version of the application
// This value is set at build time using ldflags
var Version = "0.0.0"

var (
	defaultConfigPath = "res/configuration.yaml"
	defaultPort       = 8080
)

func init() {
	configLoader := configloader.NewConfigLoader(defaultConfigPath, defaultPort)

	err := configLoader.ParseFlags()
	if err != nil {
		log.Fatalf("Parse flags failed. Error:%v\n", err)
	}

	// get the global configuration instance

	err = configLoader.LoadConfig(&config.AppConfig)
	if err != nil {
		log.Fatalf("Load config failed. Error:%v\n", err)
	}
}

func main() {
	logger, err := logger.NewZapLogger(config.AppConfig.Log)
	if err != nil {
		log.Fatalf("Create logger failed. Error:%v\n", err)
	}
	defer logger.Instance.Sync()

	dbpool, err := pgxpool.New(context.Background(), config.AppConfig.Database.ConnectionString())
	if err != nil {
		logger.Fatalf("Unable to create connection pool: %v\n", err)
	}
	defer dbpool.Close()

	logger.Infof("Connected to database %s successfully", config.AppConfig.Database.Database)

	repository.Migrate(dbpool, logger)

	repo := repository.New(dbpool)

	// Setup MinIO client
	minioCfg := config.AppConfig.Minio
	minioClient, err := minio.New(minioCfg.Endpoint(), &minio.Options{
		Creds:  credentials.NewStaticV4(minioCfg.AccessKeyID, minioCfg.SecretAccessKey, ""),
		Secure: minioCfg.UseSSL,
	})
	if err != nil {
		logger.Fatalf("Unable to initialize MinIO client: %v", err)
	}

	logger.Infof("Connected to MinIO at %s successfully", minioCfg.Endpoint())

	// Initialize MQTT client
	mqttConfig := config.AppConfig.MQTT
	mqttClient, err := mqtt.NewClient(mqttConfig, logger)
	if err != nil {
		logger.Fatal("Failed to create MQTT client. Error: %v", err)
		return
	}
	if err := mqttClient.Connect(); err != nil {
		logger.Fatalf("Failed to connect to MQTT broker: %v", err)
	}
	logger.Infof("Connected to MQTT broker at %s", mqttConfig.GetBrokerURL())

	e := echo.New()

	agentID := config.AppConfig.Agent.ID
	otpBuilder := otp.InitOTPBuilder(Version, e, logger, repo, minioClient, mqttClient, agentID, config.AppConfig.Kubernetes)

	if err := otpBuilder.Start(); err != nil {
		logger.Fatalf("Failed to start OTPManager: %v\n", err)
	}
}
