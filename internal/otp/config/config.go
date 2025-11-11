package config

import (
	"maas-go/pkg/k8s"
	"maas-go/pkg/logger"
	"maas-go/pkg/minio"
	"maas-go/pkg/mqtt"
)

var AppConfig Configuration

type Configuration struct {
	Service            ServiceConfig        `toml:"service" yaml:"service"`
	Log                logger.LoggerConfig  `toml:"log" yaml:"log"`
	Database           DatabaseConfig       `toml:"database" yaml:"database"`
	GrpcStorageService ServiceConfig        `toml:"service" yaml:"grpcStorageService"`
	Authentication     AuthenticationConfig `toml:"authentication" yaml:"authentication"`
	Otp                OtpConfig            `toml:"otp" yaml:"otp"`
	Minio              minio.Config         `toml:"minio" yaml:"minio"`
	MQTT               mqtt.Config          `toml:"mqtt" yaml:"mqtt"`
	Agent              AgentConfig          `toml:"agent" yaml:"agent"`
	Kubernetes         k8s.K8sConfig        `toml:"kubernetes" yaml:"kubernetes"`
}

func (c Configuration) Validate() error {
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

	if err := c.Minio.Validate(); err != nil {
		return err
	}

	if err := c.MQTT.Validate(); err != nil {
		return err
	}

	if err := c.Kubernetes.Validate(); err != nil {
		return err
	}

	return nil
}
