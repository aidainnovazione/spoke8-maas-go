package config

import (
	"maas-go/pkg/logger"
	"maas-go/pkg/minio"
	"maas-go/pkg/mqtt"
)

var AppConfig Configuration

type Configuration struct {
	Log   logger.LoggerConfig `toml:"log" yaml:"log"`
	Otp   OtpConfig           `toml:"otp" yaml:"otp"`
	MQTT  mqtt.Config         `toml:"mqtt" yaml:"mqtt"`
	Minio minio.Config        `toml:"minio" yaml:"minio"`
	Agent AgentConfig         `toml:"agent" yaml:"agent"`
}

func (c Configuration) Validate() error {
	if err := c.Log.Validate(); err != nil {
		return err
	}

	if err := c.MQTT.Validate(); err != nil {
		return err
	}

	if err := c.Minio.Validate(); err != nil {
		return err
	}

	return nil
}
