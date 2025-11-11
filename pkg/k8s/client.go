package k8s

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maas-go/pkg/logger"
	"os"
	"os/exec"
	"strings"

	"gopkg.in/yaml.v3"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// K8sClient wraps the Kubernetes clientset and namespace
type K8sClient struct {
	client *kubernetes.Clientset
	Cfg    K8sConfig
	logger logger.Logger
}

// NewK8sClient initializes a new Kubernetes client with a slog logger
func NewK8sClient(cfg K8sConfig, logger logger.Logger) (*K8sClient, error) {
	var restCfg *rest.Config
	var err error

	if cfg.KubeConfig != "" {
		restCfg, err = clientcmd.BuildConfigFromFlags("", cfg.KubeConfig)
		if err != nil {
			logger.Warnf("Failed to load kubeconfig from %s: %v, trying in-cluster config...", cfg.KubeConfig, err)
		}
	}

	// Fallback to in-cluster config
	if restCfg == nil {
		restCfg, err = rest.InClusterConfig()
		if err != nil {
			return nil, errors.Join(errors.New("cannot create Kubernetes client (no kubeconfig/in-cluster config)"), err)
		}
		logger.Infof("Using in-cluster Kubernetes configuration")
	}

	clientset, err := kubernetes.NewForConfig(restCfg)
	if err != nil {
		return nil, errors.Join(errors.New("failed to create Kubernetes client"), err)
	}

	return &K8sClient{
		client: clientset,
		Cfg:    cfg,
		logger: logger,
	}, nil
}

func (c *K8sClient) ListPods(ctx context.Context, namespace string) ([]corev1.Pod, error) {
	podList, err := c.client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, errors.Join(errors.New("failed to list pods"), err)
	}
	return podList.Items, nil
}

func (c *K8sClient) GetPodLogs(ctx context.Context, namespace, podName string) (string, error) {
	req := c.client.CoreV1().Pods(namespace).GetLogs(podName, &corev1.PodLogOptions{})
	stream, err := req.Stream(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to stream logs: %w", err)
	}
	defer stream.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, stream); err != nil {
		return "", fmt.Errorf("failed to read logs: %w", err)
	}
	return buf.String(), nil
}

// ApplyYAMLWithValues applies a YAML template file, replacing instance name and graph URLs
func (c *K8sClient) ApplyYAMLWithValues(ctx context.Context, yamlPath, instanceName, graphURL, streetGraphURL string) error {
	instanceName = strings.ToLower(instanceName)
	name := fmt.Sprintf("otp-instance-%s", instanceName)

	// Open YAML file
	f, err := os.ReadFile(yamlPath)
	if err != nil {
		return fmt.Errorf("failed to open yaml: %w", err)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(f))

	var updatedDocs [][]byte

	for {
		var doc yaml.Node
		if err := decoder.Decode(&doc); err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("failed to decode yaml: %w", err)
		}

		replaceAllYAMLStrings(&doc, "release-name-open-trip-planner", name)
		replaceAllYAMLStrings(&doc, "release-name", name)

		// Modify metadata.name if present
		modifyMetadataName(&doc, name)

		// Update URLs in ConfigMap
		updateConfigMapURLs(&doc, graphURL, streetGraphURL)

		// Marshal back to YAML
		out, err := yaml.Marshal(&doc)
		if err != nil {
			return fmt.Errorf("failed to marshal yaml: %w", err)
		}

		updatedDocs = append(updatedDocs, out)
	}

	// Combine multiple docs with '---'
	finalYAML := bytes.Join(updatedDocs, []byte("\n---\n"))

	// Apply YAML via kubectl
	cmd := exec.Command("kubectl", "apply", "-f", "-", "-n", c.Cfg.Namespace)
	cmd.Stdin = bytes.NewReader(finalYAML)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("kubectl apply failed: %s", out.String())
	}

	c.logger.Infof("Applied YAML for OTP instance: %s", name)
	return nil
}

// Helper: recursively update metadata.name
func modifyMetadataName(node *yaml.Node, newName string) {
	if node.Kind == yaml.MappingNode {
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			val := node.Content[i+1]
			if key.Value == "metadata" && val.Kind == yaml.MappingNode {
				for j := 0; j < len(val.Content); j += 2 {
					k := val.Content[j]
					v := val.Content[j+1]
					if k.Value == "name" {
						v.Value = newName
					}
				}
			}
			modifyMetadataName(val, newName)
		}
	} else if node.Kind == yaml.SequenceNode {
		for _, n := range node.Content {
			modifyMetadataName(n, newName)
		}
	}
}

// Helper: update ConfigMap URLs
func updateConfigMapURLs(node *yaml.Node, graphURL, streetGraphURL string) {
	if node.Kind == yaml.MappingNode {
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			val := node.Content[i+1]

			if key.Value == "build-config.json" && val.Kind == yaml.ScalarNode {
				val.Style = yaml.LiteralStyle // ensures use of '|'
				val.Value = fmt.Sprintf(`{
  			"graph": "%s",
  			"streetGraph": "%s"
			}`, graphURL, streetGraphURL)
			}

			updateConfigMapURLs(val, graphURL, streetGraphURL)
		}
	} else if node.Kind == yaml.SequenceNode {
		for _, n := range node.Content {
			updateConfigMapURLs(n, graphURL, streetGraphURL)
		}
	}
}

// Helper: recursively replace all string values in YAML
func replaceAllYAMLStrings(node *yaml.Node, old, new string) {
	if node == nil {
		return
	}
	if node.Kind == yaml.ScalarNode && node.Tag == "!!str" {
		node.Value = strings.ReplaceAll(node.Value, old, new)
	}
	for _, child := range node.Content {
		replaceAllYAMLStrings(child, old, new)
	}
}

// DeleteOTPPod deletes all Kubernetes resources related to a specific OTP instance
func (c *K8sClient) DeleteOTPPod(ctx context.Context, instanceName string) error {
	name := c.instanceName(instanceName)
	c.logger.Infof("Deleting resources for OTP instance: %s", name)

	// Order matters: delete ingress, deployment, service, configmap, serviceaccount (optional)
	deleteFns := []struct {
		resource string
		deleteFn func() error
	}{
		{
			resource: "Ingress",
			deleteFn: func() error {
				return c.client.NetworkingV1().Ingresses(c.Cfg.Namespace).Delete(ctx, name, metav1.DeleteOptions{})
			},
		},
		{
			resource: "Deployment",
			deleteFn: func() error {
				return c.client.AppsV1().Deployments(c.Cfg.Namespace).Delete(ctx, name, metav1.DeleteOptions{})
			},
		},
		{
			resource: "Service",
			deleteFn: func() error {
				return c.client.CoreV1().Services(c.Cfg.Namespace).Delete(ctx, name, metav1.DeleteOptions{})
			},
		},
		{
			resource: "ConfigMap",
			deleteFn: func() error {
				return c.client.CoreV1().ConfigMaps(c.Cfg.Namespace).Delete(ctx, "otp-config", metav1.DeleteOptions{})
			},
		},
		{
			resource: "ServiceAccount",
			deleteFn: func() error {
				return c.client.CoreV1().ServiceAccounts(c.Cfg.Namespace).Delete(ctx, name, metav1.DeleteOptions{})
			},
		},
		{
			resource: "Pod",
			deleteFn: func() error {
				// Delete all pods matching the instance name prefix (since Deployment might manage them)
				pods, err := c.client.CoreV1().Pods(c.Cfg.Namespace).List(ctx, metav1.ListOptions{
					LabelSelector: fmt.Sprintf("app.kubernetes.io/instance=%s", name),
				})
				if err != nil {
					return err
				}
				for _, pod := range pods.Items {
					if err := c.client.CoreV1().Pods(c.Cfg.Namespace).Delete(ctx, pod.Name, metav1.DeleteOptions{}); err != nil && !apierrors.IsNotFound(err) {
						return err
					}
				}
				return nil
			},
		},
	}

	for _, d := range deleteFns {
		if err := d.deleteFn(); err != nil {
			if apierrors.IsNotFound(err) {
				c.logger.Debugf("%s %s not found — skipping", d.resource, name)
				continue
			}
			c.logger.Errorf("Failed to delete %s %s: %v", d.resource, name, err)
			return fmt.Errorf("failed to delete %s: %w", d.resource, err)
		}
		c.logger.Infof("Deleted %s: %s", d.resource, name)
	}

	c.logger.Infof("All resources deleted for OTP instance: %s", name)
	return nil
}

func (c *K8sClient) instanceName(instanceName string) string {
	sanitized := strings.ToLower(strings.ReplaceAll(instanceName, "_", "-"))
	return fmt.Sprintf("otp-instance-%s", sanitized)
}
