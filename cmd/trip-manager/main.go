package main

import (
	"context"
	"log"
	tripmanager "maas-go/internal/trip-manager"
	"maas-go/internal/trip-manager/config"
	"maas-go/internal/trip-manager/repository"
	"maas-go/pkg/configloader"
	"maas-go/pkg/dsrm"
	"maas-go/pkg/logger"
	notificationclient "maas-go/pkg/notification-client"
	"maas-go/pkg/otp"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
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
		logger.Fatalf("Unable to create cnnection pool: %v\n", err)
	}
	defer dbpool.Close()
	logger.Infof("Connected to database %s successfully", config.AppConfig.Database.Database)

	repository.Migrate(dbpool, logger)

	queries := repository.New(dbpool)

	e := echo.New()

	notificationClient, err := notificationclient.NewNotificationClient(&config.AppConfig.Notification)
	if err != nil {
		logger.Fatalf("Failed to create notification client: %v", err)
	}

	dsrmClient := dsrm.NewDSRMClient(config.AppConfig.DSRM, logger)

	otpClient := otp.NewOTPClient(config.AppConfig.OTP)

	tripManager := tripmanager.InitTripManager(Version, e, logger, queries, dsrmClient, otpClient, notificationClient)
	err = tripManager.Start()
	if err != nil {
		logger.Fatalf("Start TripManager failed: %v", err)
	}
}
