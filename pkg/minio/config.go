package minio

import "fmt"

type Config struct {
	Host            string `toml:"host" yaml:"host"`
	Port            int    `toml:"port" yaml:"port"`
	AccessKeyID     string `toml:"accessKeyId" yaml:"accessKeyId"`
	SecretAccessKey string `toml:"secretAccessKey" yaml:"secretAccessKey"`
	UseSSL          bool   `toml:"useSsl" yaml:"useSsl"`
}

// Validate checks for required fields and valid port ranges
func (c *Config) Validate() error {
	if c.Host == "" {
		return fmt.Errorf("minio host is required")
	}
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("minio port must be between 1 and 65535")
	}
	if c.AccessKeyID == "" {
		return fmt.Errorf("minio access_key_id is required")
	}
	if c.SecretAccessKey == "" {
		return fmt.Errorf("minio secret_access_key is required")
	}
	return nil
}

// Endpoint builds the API endpoint (host:port)
func (c *Config) Endpoint() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// ConnectionString returns a full connection-style string
func (c *Config) ConnectionString() string {
	protocol := "http"
	if c.UseSSL {
		protocol = "https"
	}
	return fmt.Sprintf("%s://%s:%s@%s",
		protocol, c.AccessKeyID, c.SecretAccessKey, c.Endpoint())
}

// PublicReadPolicy returns a policy string that allows public read access to all objects in a bucket.
func (c *Config) PublicReadPolicy(bucket string) string {
	return fmt.Sprintf(`{
		"Version": "2012-10-17",
		"Statement": [
			{
				"Effect": "Allow",
				"Principal": "*",
				"Action": ["s3:GetObject"],
				"Resource": ["arn:aws:s3:::%s/*"]
			}
		]
	}`, bucket)
}
