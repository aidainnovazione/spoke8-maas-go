package mqtt

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Config holds MQTT client configuration.
type Config struct {
	Schema               string        `toml:"schema" yaml:"schema"`
	Host                 string        `toml:"host" yaml:"host"`
	Port                 int           `toml:"port" yaml:"port"`
	Qos                  int           `toml:"qos" yaml:"qos"`
	KeepAlive            time.Duration `toml:"keepAlive" yaml:"keepAlive"`
	PingTimeout          time.Duration `toml:"pingTimeout" yaml:"pingTimeout"`
	ClientId             string        `toml:"clientId" yaml:"clientId"`
	CredentialsRetryTime time.Duration `toml:"credentialsRetryTime" yaml:"credentialsRetryTime"`
	CredentialsRetryWait time.Duration `toml:"credentialsRetryWait" yaml:"credentialsRetryWait"`
	RetryInterval        time.Duration `toml:"retryInterval" yaml:"retryInterval"` // Interval between retries for database operations
	SkipCertVerify       bool          `toml:"skipCertVerify" yaml:"skipCertVerify"`
	AuthMode             string        `toml:"authMode" yaml:"authMode"`
	Username             string        `toml:"username" yaml:"username"`
	Password             string        `toml:"password" yaml:"password"`
	BaseTopic            string        `toml:"baseTopic" yaml:"baseTopic"`
}

func (c *Config) GetBrokerURL() string {
	return fmt.Sprintf("%s://%s:%d", c.Schema, c.Host, c.Port)
}

func (c *Config) Validate() error {
	if c.Schema == "" {
		return fmt.Errorf("schema is required")
	}
	if c.Host == "" {
		return fmt.Errorf("host is required")
	}
	if c.Port == 0 {
		return fmt.Errorf("port is required")
	}
	if c.AuthMode == "usernamepassword" {
		if c.Username == "" {
			return fmt.Errorf("username is required")
		}
		if c.Password == "" {
			return fmt.Errorf("password is required")
		}
	}
	return nil
}

func (c *Config) SetDefaults() {
	if c.Qos == 0 {
		c.Qos = 0
	}
	if c.KeepAlive == 0 {
		c.KeepAlive = 30 * time.Second
	}
	if c.PingTimeout == 0 {
		c.PingTimeout = 10 * time.Second
	}
	if c.ClientId == "" {
		c.ClientId = uuid.New().String()
	}
	if c.CredentialsRetryTime == 0 {
		c.CredentialsRetryTime = 10 * time.Second
	}
	if c.CredentialsRetryWait == 0 {
		c.CredentialsRetryWait = 5 * time.Second
	}
	if c.RetryInterval == 0 {
		c.RetryInterval = 10 * time.Second
	}
	if c.AuthMode == "" {
		c.AuthMode = "none"
	}
	if c.BaseTopic == "" {
		c.BaseTopic = "#"
	}
}
