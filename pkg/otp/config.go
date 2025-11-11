package otp

type OTPConfig struct {
	Enable bool   `toml:"enable" yaml:"enable"`
	Url    string `toml:"url" yaml:"url"`
}
