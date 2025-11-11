package k8s

import "fmt"

type K8sConfig struct {
	KubeConfig    string `yaml:"kubeConfig"`
	Namespace     string `yaml:"namespace"`
	Port          int32  `yaml:"port"`
	ClusterDomain string `yaml:"clusterDomain"`
	Scheme        string `yaml:"scheme"`
	FilePath      string `yaml:"filePath"`
}

func (c *K8sConfig) Validate() error {
	if c.Namespace == "" {
		return fmt.Errorf("namespace is required")
	}
	if c.Port == 0 {
		return fmt.Errorf("port is required")
	}
	if c.ClusterDomain == "" {
		return fmt.Errorf("clusterDomain is required")
	}
	if c.Scheme == "" {
		return fmt.Errorf("scheme is required")
	}
	if c.FilePath == "" {
		return fmt.Errorf("filePath is required")
	}
	return nil
}
