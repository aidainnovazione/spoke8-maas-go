package service

import (
	"context"
	"fmt"
	"io"
	"maas-go/internal/otp-builder-agent/config"
	"maas-go/internal/otp/model"
	"maas-go/internal/otp/repository"
	"maas-go/pkg/k8s"
	"maas-go/pkg/logger"
	"maas-go/pkg/mqtt"
	"os"
	"path/filepath"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/minio/minio-go/v7"
)

type InstanceService struct {
	repo        *repository.Queries
	logger      logger.Logger
	publisher   *mqtt.Client
	agentID     string
	K8sClient   *k8s.K8sClient
	minioClient *minio.Client
}

func NewInstanceService(repo *repository.Queries, logger logger.Logger, publisher *mqtt.Client, agentID string, k8sConfig k8s.K8sConfig, minioClient *minio.Client) *InstanceService {
	k8sClient, err := k8s.NewK8sClient(k8sConfig, logger)
	if err != nil {
		logger.Fatalf("failed to create k8s client: %v", err)
	}

	return &InstanceService{
		repo:        repo,
		logger:      logger,
		publisher:   publisher,
		agentID:     agentID,
		K8sClient:   k8sClient,
		minioClient: minioClient,
	}
}

func (s *InstanceService) CreateInstance(ctx context.Context, instance model.Instance, user string, tenant string) (*model.Instance, error) {
	created, err := s.repo.CreateInstance(ctx, repository.CreateInstanceParams{
		Name:   instance.Name,
		Status: "OFF",
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}

	if instance.Build.ID != 0 {
		err = s.repo.LinkInstanceToBuild(ctx, repository.LinkInstanceToBuildParams{
			InstanceID: created.ID,
			BuildID:    instance.Build.ID,
		})
		if err != nil {
			return nil, err
		}
	}

	instanceModel := model.Instance{
		ID:        created.ID,
		Name:      created.Name,
		Status:    model.Status(created.Status),
		CreatedAt: created.CreatedAt,
		UpdatedAt: created.UpdatedAt,
		User:      created.User,
		Tenant:    created.Tenant,
	}

	buildRow, err := s.repo.GetBuildForInstance(ctx, created.ID)
	if err == nil && buildRow.StartDate != nil && buildRow.EndDate != nil {
		var errMsg string
		if buildRow.Logs != nil {
			errMsg = *buildRow.Logs
		} else {
			errMsg = ""
		}

		build := model.Build{
			ID:             buildRow.ID,
			Name:           buildRow.Name,
			StartDate:      *buildRow.StartDate,
			EndDate:        *buildRow.EndDate,
			Status:         model.Status(buildRow.Status),
			Logs:           errMsg,
			Configurations: buildRow.Configurations.String,
			CreatedAt:      buildRow.CreatedAt,
			UpdatedAt:      buildRow.UpdatedAt,
			User:           buildRow.User,
			Tenant:         buildRow.Tenant,
		}

		feeds, err := s.repo.GetFeedsForBuild(ctx, buildRow.ID)
		if err == nil {
			for _, f := range feeds {
				build.TransitFeeds = append(build.TransitFeeds, model.TransitFeed{
					ID:          f.ID,
					FeedId:      f.Feedid,
					SnapshotURL: f.Snapshoturl,
					Type:        f.Type,
					Region:      f.Region,
					CreatedAt:   f.CreatedAt,
					UpdatedAt:   f.UpdatedAt,
					User:        f.User,
					Tenant:      f.Tenant,
				})
			}
		}

		instanceModel.Build = build
	}

	return &instanceModel, nil
}

func (s *InstanceService) GetInstance(ctx context.Context, id int32, user string, tenant string) (*model.Instance, error) {
	instRow, err := s.repo.GetInstance(ctx, repository.GetInstanceParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}

	dao := &repository.InstanceDao{Instance: instRow}
	instance := dao.ToModel()

	buildRow, err := s.repo.GetBuildForInstance(ctx, id)
	if err == nil && buildRow.StartDate != nil && buildRow.EndDate != nil {
		var errMsg string
		if buildRow.Logs != nil {
			errMsg = *buildRow.Logs
		} else {
			errMsg = ""
		}

		build := model.Build{
			ID:             buildRow.ID,
			Name:           buildRow.Name,
			StartDate:      *buildRow.StartDate,
			EndDate:        *buildRow.EndDate,
			Status:         model.Status(buildRow.Status),
			Logs:           errMsg,
			Configurations: buildRow.Configurations.String,
			CreatedAt:      buildRow.CreatedAt,
			UpdatedAt:      buildRow.UpdatedAt,
			User:           buildRow.User,
			Tenant:         buildRow.Tenant,
		}

		feeds, err := s.repo.GetFeedsForBuild(ctx, buildRow.ID)
		if err == nil {
			for _, f := range feeds {
				build.TransitFeeds = append(build.TransitFeeds, model.TransitFeed{
					ID:          f.ID,
					FeedId:      f.Feedid,
					SnapshotURL: f.Snapshoturl,
					Type:        f.Type,
					Region:      f.Region,
					CreatedAt:   f.CreatedAt,
					UpdatedAt:   f.UpdatedAt,
					User:        f.User,
					Tenant:      f.Tenant,
				})
			}
		}

		instance.Build = build
	}

	return &instance, nil
}

func (s *InstanceService) ListInstances(ctx context.Context, user, tenant string) ([]model.Instance, error) {
	rows, err := s.repo.ListInstances(ctx, repository.ListInstancesParams{
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}

	var result []model.Instance
	for _, row := range rows {
		dao := &repository.InstanceDao{Instance: row}
		instance := dao.ToModel()

		buildRow, err := s.repo.GetBuildForInstance(ctx, instance.ID)
		if err == nil && buildRow.StartDate != nil && buildRow.EndDate != nil {
			var errMsg string
			if buildRow.Logs != nil {
				errMsg = *buildRow.Logs
			} else {
				errMsg = ""
			}

			instance.Build = model.Build{
				ID:             buildRow.ID,
				Name:           buildRow.Name,
				StartDate:      *buildRow.StartDate,
				EndDate:        *buildRow.EndDate,
				Status:         model.Status(buildRow.Status),
				Logs:           errMsg,
				Configurations: buildRow.Configurations.String,
				CreatedAt:      buildRow.CreatedAt,
				UpdatedAt:      buildRow.UpdatedAt,
				User:           buildRow.User,
				Tenant:         buildRow.Tenant,
			}
		}

		feeds, err := s.repo.GetFeedsForBuild(ctx, buildRow.ID)
		if err == nil {
			var modelFeeds []model.TransitFeed
			for _, f := range feeds {
				modelFeeds = append(modelFeeds, model.TransitFeed{
					ID:          f.ID,
					FeedId:      f.Feedid,
					SnapshotURL: f.Snapshoturl,
					Type:        f.Type,
					Region:      f.Region,
					CreatedAt:   f.CreatedAt,
					UpdatedAt:   f.UpdatedAt,
					User:        f.User,
					Tenant:      f.Tenant,
				})
			}
			instance.Build.TransitFeeds = modelFeeds
		}

		result = append(result, instance)
	}

	return result, nil
}

func (s *InstanceService) UpdateInstanceStatus(ctx context.Context, id int32, status, errMsg, user, tenant string) (*model.Instance, error) {
	updated, err := s.repo.UpdateInstanceStatus(ctx, repository.UpdateInstanceStatusParams{
		ID:     id,
		Status: repository.InstanceStatus(status),
		Error:  pgtype.Text{String: errMsg, Valid: true},
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}

	dao := &repository.InstanceDao{Instance: updated}
	instance := dao.ToModel()

	buildRow, err := s.repo.GetBuildForInstance(ctx, id)
	if err == nil && buildRow.StartDate != nil && buildRow.EndDate != nil {
		var errMsg string
		if buildRow.Logs != nil {
			errMsg = *buildRow.Logs
		} else {
			errMsg = ""
		}

		build := model.Build{
			ID:             buildRow.ID,
			Name:           buildRow.Name,
			StartDate:      *buildRow.StartDate,
			EndDate:        *buildRow.EndDate,
			Status:         model.Status(buildRow.Status),
			Logs:           errMsg,
			Configurations: buildRow.Configurations.String,
			CreatedAt:      buildRow.CreatedAt,
			UpdatedAt:      buildRow.UpdatedAt,
			User:           buildRow.User,
			Tenant:         buildRow.Tenant,
		}

		feeds, err := s.repo.GetFeedsForBuild(ctx, buildRow.ID)
		if err == nil {
			for _, f := range feeds {
				build.TransitFeeds = append(build.TransitFeeds, model.TransitFeed{
					ID:          f.ID,
					FeedId:      f.Feedid,
					SnapshotURL: f.Snapshoturl,
					Type:        f.Type,
					Region:      f.Region,
					CreatedAt:   f.CreatedAt,
					UpdatedAt:   f.UpdatedAt,
					User:        f.User,
					Tenant:      f.Tenant,
				})
			}
		}

		instance.Build = build
	}

	return &instance, nil
}

func (s *InstanceService) DeleteInstance(ctx context.Context, id int32, user, tenant string) error {
	if err := s.repo.DeleteInstanceBuild(ctx, id); err != nil {
		return err
	}
	return s.repo.DeleteInstance(ctx, repository.DeleteInstanceParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
}

func (s *InstanceService) StartInstance(ctx context.Context, instance model.Instance, user, tenant string) (*model.Instance, error) {
	s.logger.Infof("Starting instance %d for tenant %s", instance.ID, tenant)

	localDir := config.InstanceWorkingDir(instance.ID)
	if err := os.MkdirAll(localDir, 0755); err != nil {
		errMsg := fmt.Sprintf("failed to create local dir: %v", err)
		s.logger.Errorf(errMsg)
		s.markInstanceFailed(ctx, instance.ID, errMsg, user, tenant)
		return nil, fmt.Errorf(errMsg)
	}

	localGraphPath := filepath.Join(localDir, "graph.obj")
	objectPath := fmt.Sprintf("builds/%d_%s/graph.obj", instance.Build.ID, instance.Build.Name)
	if err := s.downloadFromMinio(tenant, objectPath, localGraphPath); err != nil {
		errMsg := fmt.Sprintf("failed to download build: %v", err)
		s.logger.Errorf(errMsg)
		s.markInstanceFailed(ctx, instance.ID, errMsg, user, tenant)
		return nil, fmt.Errorf(errMsg)
	}

	// Apply YAML template
	if err := s.K8sClient.ApplyYAMLWithValues(ctx, s.K8sClient.Cfg.FilePath, instance.Name, "", ""); err != nil {
		errMsg := fmt.Sprintf("failed to apply YAML for instance: %v", err)
		s.logger.Errorf(errMsg)
		s.markInstanceFailed(ctx, instance.ID, errMsg, user, tenant)
		return nil, fmt.Errorf(errMsg)
	}

	// Mark as PENDING initially
	if _, err := s.repo.UpdateInstanceStatus(ctx, repository.UpdateInstanceStatusParams{
		ID:     instance.ID,
		Status: "PENDING",
		Error:  pgtype.Text{Valid: false},
		User:   user,
		Tenant: tenant,
	}); err != nil {
		s.logger.Errorf("failed to mark instance pending: %v", err)
	}

	// Wait for pod to start and monitor status
	instanceName := fmt.Sprintf("otp-instance-%s", strings.ToLower(instance.Name))
	namespace := s.K8sClient.Cfg.Namespace

	podRunning := false
	timeout := time.After(3 * time.Minute)
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()

	for {
		select {
		case <-ctx.Done():
			errMsg := "context cancelled while waiting for pod"
			s.markInstanceFailed(ctx, instance.ID, errMsg, user, tenant)
			return nil, fmt.Errorf(errMsg)

		case <-timeout:
			errMsg := "timed out waiting for pod to start"
			s.markInstanceFailed(ctx, instance.ID, errMsg, user, tenant)
			return nil, fmt.Errorf(errMsg)

		case <-tick.C:
			pods, err := s.K8sClient.ListPods(ctx, namespace)
			if err != nil {
				s.logger.Errorf("failed to list pods: %v", err)
				continue
			}

			for _, pod := range pods {
				if strings.Contains(pod.Name, instanceName) {
					switch pod.Status.Phase {
					case corev1.PodPending:
						s.logger.Infof("Pod %s is still pending...", pod.Name)
					case corev1.PodRunning:
						podRunning = true
					case corev1.PodFailed:
						// Get logs
						logs, logErr := s.K8sClient.GetPodLogs(ctx, namespace, pod.Name)
						if logErr != nil {
							s.logger.Errorf("failed to get pod logs: %v", logErr)
						}
						errMsg := fmt.Sprintf("pod failed: %s\nLogs:\n%s", pod.Name, logs)
						s.markInstanceFailed(ctx, instance.ID, errMsg, user, tenant)
						return nil, fmt.Errorf(errMsg)
					}
				}
			}
		}

		if podRunning {
			break
		}
	}

	// Mark as RUNNING
	instance.Status = "RUNNING"
	if _, err := s.repo.UpdateInstanceStatus(ctx, repository.UpdateInstanceStatusParams{
		ID:     instance.ID,
		Status: "RUNNING",
		Error:  pgtype.Text{Valid: false},
		User:   user,
		Tenant: tenant,
	}); err != nil {
		errMsg := fmt.Sprintf("failed to update instance status: %v", err)
		s.logger.Errorf(errMsg)
		s.markInstanceFailed(ctx, instance.ID, errMsg, user, tenant)
		return nil, fmt.Errorf(errMsg)
	}

	s.logger.Infof("Instance %d successfully started and running", instance.ID)
	return &instance, nil
}

func (s *InstanceService) StopInstance(ctx context.Context, instance model.Instance, user, tenant string) (*model.Instance, error) {
	s.logger.Infof("Stopping instance %d for tenant %s", instance.ID, tenant)

	if err := s.K8sClient.DeleteOTPPod(ctx, instance.Name); err != nil {
		errMsg := fmt.Sprintf("failed to delete pod: %v", err)
		s.logger.Errorf(errMsg)
		s.markInstanceFailed(ctx, instance.ID, errMsg, user, tenant)
		return nil, fmt.Errorf(errMsg)
	}

	instance.Status = "OFF"
	if _, err := s.repo.UpdateInstanceStatus(ctx, repository.UpdateInstanceStatusParams{
		ID:     instance.ID,
		Status: "OFF",
		Error:  pgtype.Text{Valid: false},
		User:   user,
		Tenant: tenant,
	}); err != nil {
		errMsg := fmt.Sprintf("failed to update instance status: %v", err)
		s.logger.Errorf(errMsg)
		s.markInstanceFailed(ctx, instance.ID, errMsg, user, tenant)
		return nil, fmt.Errorf(errMsg)
	}

	s.logger.Infof("Instance %d stopped successfully", instance.ID)
	return &instance, nil
}

func (s *InstanceService) downloadFromMinio(bucket, object, dest string) error {
	ctx := context.Background()
	obj, err := s.minioClient.GetObject(ctx, bucket, object, minio.GetObjectOptions{})
	if err != nil {
		return fmt.Errorf("get object from MinIO: %w", err)
	}
	defer obj.Close()

	out, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, obj); err != nil {
		return fmt.Errorf("copy object: %w", err)
	}

	return nil
}

func (s *InstanceService) markInstanceFailed(ctx context.Context, id int32, errMsg, user, tenant string) {
	s.logger.Warnf("Marking instance %d as FAILED: %s", id, errMsg)
	_, err := s.repo.UpdateInstanceStatus(ctx, repository.UpdateInstanceStatusParams{
		ID:     id,
		Status: "FAILED",
		Error:  pgtype.Text{String: errMsg, Valid: true},
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		s.logger.Errorf("Failed to update instance %d to FAILED: %v", id, err)
	}
}

func (s *InstanceService) GetRunningInstanceTarget(ctx context.Context, instanceName string, path string) (string, error) {
	// Fetch instance info
	instances, err := s.ListInstances(ctx, "", "")
	if err != nil {
		return "", fmt.Errorf("failed to list instances: %w", err)
	}

	var found bool
	for _, inst := range instances {
		if inst.Name == instanceName && inst.Status == "RUNNING" {
			found = true
			break
		}
	}

	if !found {
		return "", fmt.Errorf("instance %s not running", instanceName)
	}

	// Clean up path (remove trailing slashes etc.)
	if path == "" {
		path = "/"
	}

	k8sCfg := s.K8sClient.Cfg
	target := fmt.Sprintf("%s://%s.%s.%s:%d%s",
		k8sCfg.Scheme,
		instanceName,
		k8sCfg.Namespace,
		k8sCfg.ClusterDomain,
		k8sCfg.Port,
		path,
	)

	return target, nil
}
