package config

import "path/filepath"

type OtpConfig struct {
	BaseDir    string `yaml:"baseDir"`
	WorkingDir string `yaml:"workingDir"`
	JarName    string `yaml:"jarName"`
}

// JarPath returns the absolute path to the jar file
func JarPath() string {
	jarPath := filepath.Join(AppConfig.Otp.BaseDir, AppConfig.Otp.JarName)
	absPath, err := filepath.Abs(jarPath)
	if err != nil {
		return jarPath
	}
	return absPath
}

// FullWorkingDir returns the full path to the working directory
func FullWorkingDir() string {
	dir := filepath.Join(AppConfig.Otp.BaseDir, AppConfig.Otp.WorkingDir)
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return dir
	}
	return absDir
}
