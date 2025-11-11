package config

import (
	"fmt"
	"path/filepath"
)

type OtpConfig struct {
	BaseDir     string `yaml:"baseDir"`
	WorkingDir  string `yaml:"workingDir"`
	BuildStreet bool   `yaml:"buildStreet"`
	JarName     string `yaml:"jarName"`
	Production  bool   `yaml:"production"`
}

// JarPath returns the absolute path to the jar file
func JarPath() string {
	return filepath.Join(AppConfig.Otp.JarName)
}

// FullWorkingDir returns the full path to the working directory
func FullWorkingDir() string {
	absDir, err := filepath.Abs(AppConfig.Otp.BaseDir)
	if err != nil {
		return AppConfig.Otp.BaseDir
	}
	return absDir
}

func InstanceWorkingDir(instanceID int32) string {
	dir := filepath.Join(AppConfig.Otp.BaseDir, fmt.Sprintf("instance_%d", instanceID))
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return dir
	}
	return absDir
}
