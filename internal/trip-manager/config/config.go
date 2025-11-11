package config

import (
	"maas-go/pkg/dsrm"
	"maas-go/pkg/logger"
	notificationclient "maas-go/pkg/notification-client"
	"maas-go/pkg/otp"
)

var AppConfig Configuration

type Configuration struct {
	Service            ServiceConfig                         `toml:"service" yaml:"service"`
	Log                logger.LoggerConfig                   `toml:"log" yaml:"log"`
	Database           DatabaseConfig                        `toml:"database" yaml:"database"`
	GrpcStorageService ServiceConfig                         `toml:"service" yaml:"grpcStorageService"`
	Authentication     AuthenticationConfig                  `toml:"authentication" yaml:"authentication"`
	DSRM               dsrm.DSRMConfig                       `toml:"dsrm" yaml:"dsrm"`
	OTP                otp.OTPConfig                         `toml:"otp" yaml:"otp"`
	Notification       notificationclient.NotificationConfig `toml:"notification" yaml:"notification""`
}

func (c *Configuration) Validate() error {
	if err := c.Service.Validate(); err != nil {
		return err
	}

	if err := c.Log.Validate(); err != nil {
		return err
	}

	// if err := c.Database.Validate(); err != nil {
	// 	return err
	// }

	if err := c.Authentication.Validate(); err != nil {
		return err
	}

	if err := c.Notification.Validate(); err != nil {
		return err
	}

	return nil
}
