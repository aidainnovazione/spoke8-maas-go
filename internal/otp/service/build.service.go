package service

import (
	"context"
	"encoding/json"
	"fmt"
	"maas-go/internal/otp/model"
	"maas-go/internal/otp/repository"
	"maas-go/pkg/logger"
	"maas-go/pkg/mqtt"
	"sync"

	pahomqtt "github.com/eclipse/paho.mqtt.golang"
)

type BuildService struct {
	repo      *repository.Queries
	publisher *mqtt.Client
	logger    logger.Logger
	agentID   string

	mu        sync.Mutex
	callbacks map[int32][]func(msg string)
}

func NewBuildService(repo *repository.Queries, publisher *mqtt.Client, logger logger.Logger, agentID string) *BuildService {
	s := &BuildService{
		repo:      repo,
		publisher: publisher,
		logger:    logger,
		agentID:   agentID,
		callbacks: make(map[int32][]func(msg string)),
	}

	if err := s.initStatusSubscription(); err != nil {
		logger.Errorf("failed to init status subscription: %v", err)
	}
	return s
}

func (s *BuildService) CreateBuild(ctx context.Context, build model.Build, user string, tenant string) (*model.Build, error) {
	created, err := s.repo.CreateBuild(ctx, repository.CreateBuildParams{
		Name:   build.Name,
		Status: "SCHEDULED",
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}

	var linkedFeeds []model.TransitFeed
	for _, feed := range build.TransitFeeds {
		existingFeed, err := s.repo.GetTransitFeedById(ctx, repository.GetTransitFeedByIdParams{
			ID:     feed.ID,
			User:   user,
			Tenant: tenant,
		})
		var ID int32
		if err == nil {
			ID = existingFeed.ID
		}

		err = s.repo.LinkBuildToFeed(ctx, repository.LinkBuildToFeedParams{
			BuildID:       created.ID,
			TransitFeedID: ID,
		})
		if err != nil {
			return nil, err
		}

		linkedFeeds = append(linkedFeeds, model.TransitFeed{
			ID:          existingFeed.ID,
			FeedId:      existingFeed.Feedid,
			SnapshotURL: existingFeed.Snapshoturl,
			Type:        existingFeed.Type,
			Region:      existingFeed.Region,
			CreatedAt:   existingFeed.CreatedAt,
			UpdatedAt:   existingFeed.UpdatedAt,
			User:        existingFeed.User,
			Tenant:      existingFeed.Tenant,
		})
	}

	return &model.Build{
		ID:           created.ID,
		Name:         created.Name,
		TransitFeeds: linkedFeeds,
		Status:       model.Status(created.Status),
		User:         created.User,
		Tenant:       created.Tenant,
	}, nil
}

func (s *BuildService) GetBuildById(ctx context.Context, id int32, user string, tenant string) (*model.Build, error) {
	build, err := s.repo.GetBuildById(ctx, repository.GetBuildByIdParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}

	feeds, err := s.repo.GetFeedsForBuild(ctx, id)
	if err != nil {
		return nil, err
	}

	var transitFeeds []model.TransitFeed
	for _, f := range feeds {
		transitFeeds = append(transitFeeds, model.TransitFeed{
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

	b := repository.Build{
		ID:        build.ID,
		Name:      build.Name,
		StartDate: build.StartDate,
		EndDate:   build.EndDate,
		Status:    build.Status,
		Logs:      build.Logs,
		CreatedAt: build.CreatedAt,
		UpdatedAt: build.UpdatedAt,
		User:      build.User,
		Tenant:    build.Tenant,
	}

	dao := &repository.BuildDao{Build: b}
	result := dao.ToModel()
	result.TransitFeeds = transitFeeds
	return &result, nil
}

func (s *BuildService) ListBuilds(ctx context.Context, user string, tenant string) ([]model.Build, error) {
	list, err := s.repo.ListBuilds(ctx, repository.ListBuildsParams{
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}

	result := make([]model.Build, 0, len(list))
	for _, b := range list {
		build := repository.Build{
			ID:        b.ID,
			Name:      b.Name,
			StartDate: b.StartDate,
			EndDate:   b.EndDate,
			Status:    b.Status,
			Logs:      b.Logs,
			CreatedAt: b.CreatedAt,
			UpdatedAt: b.UpdatedAt,
			User:      b.User,
			Tenant:    b.Tenant,
		}
		dao := &repository.BuildDao{Build: build}
		buildModel := dao.ToModel()

		// Fetch feeds for this build
		feeds, err := s.repo.GetFeedsForBuild(ctx, b.ID)
		if err != nil {
			return nil, err
		}

		var transitFeeds []model.TransitFeed
		for _, f := range feeds {
			transitFeeds = append(transitFeeds, model.TransitFeed{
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
		buildModel.TransitFeeds = transitFeeds

		result = append(result, buildModel)
	}
	return result, nil
}

func (s *BuildService) UpdateBuild(ctx context.Context, build model.Build, user string, tenant string) (*model.Build, error) {
	// First update the build metadata
	updated, err := s.repo.UpdateBuild(ctx, repository.UpdateBuildParams{
		ID:     build.ID,
		Name:   build.Name,
		Status: repository.BuildStatus(build.Status),
		Logs:   &build.Logs,
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}

	// Delete old feed associations
	if err := s.repo.DeleteBuildFeeds(ctx, build.ID); err != nil {
		return nil, err
	}

	// Insert new feed associations
	for _, feed := range build.TransitFeeds {
		// Validate feed exists
		existingFeed, err := s.repo.GetTransitFeedById(ctx, repository.GetTransitFeedByIdParams{
			ID:     feed.ID,
			User:   user,
			Tenant: tenant,
		})
		if err != nil {
			return nil, err
		}

		if err := s.repo.LinkBuildToFeed(ctx, repository.LinkBuildToFeedParams{
			BuildID:       build.ID,
			TransitFeedID: existingFeed.ID,
		}); err != nil {
			return nil, err
		}
	}

	// Rebuild result object
	dao := &repository.BuildDao{Build: repository.Build{
		ID:        updated.ID,
		Name:      updated.Name,
		Status:    updated.Status,
		Logs:      updated.Logs,
		CreatedAt: updated.CreatedAt,
		UpdatedAt: updated.UpdatedAt,
		User:      updated.User,
		Tenant:    updated.Tenant,
	}}
	result := dao.ToModel()

	// Fetch linked feeds
	feeds, err := s.repo.GetFeedsForBuild(ctx, updated.ID)
	if err != nil {
		return nil, err
	}

	for _, f := range feeds {
		result.TransitFeeds = append(result.TransitFeeds, model.TransitFeed{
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

	return &result, nil
}

func (s *BuildService) DeleteBuild(ctx context.Context, id int32, user string, tenant string) error {
	if err := s.repo.DeleteBuildFeeds(ctx, id); err != nil {
		return err
	}
	return s.repo.DeleteBuild(ctx, repository.DeleteBuildParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
}

func (s *BuildService) StartBuild(ctx context.Context, build model.Build, user, tenant string) error {
	bMsg := model.BuildMessage{
		Action: "start",
		Build:  build,
		User:   user,
		Tenant: tenant,
	}

	payload, err := json.Marshal(bMsg)
	if err != nil {
		return fmt.Errorf("failed to marshal build message: %w", err)
	}

	topic := fmt.Sprintf("/otp-builder/agent/%s", s.agentID)
	if err := s.publisher.Publish(topic, false, payload); err != nil {
		return fmt.Errorf("failed to publish start build message: %w", err)
	}

	if err := s.repo.UpdateBuildStatus(ctx, repository.UpdateBuildStatusParams{
		ID:      build.ID,
		User:    user,
		Tenant:  tenant,
		Column4: repository.BuildStatus("RUNNING"),
		Logs:    &build.Logs,
	}); err != nil {
		s.logger.Errorf("Failed to update build %d: %v", build.ID, err)
	}

	s.logger.Infof("Build %d started", build.ID)
	return nil
}

func (s *BuildService) StopBuild(ctx context.Context, build model.Build, user, tenant string) error {
	bMsg := model.BuildMessage{
		Action: "stop",
		Build:  build,
		User:   user,
		Tenant: tenant,
	}

	payload, err := json.Marshal(bMsg)
	if err != nil {
		s.logger.Errorf("Failed to marshal build message: %v", err)
		return fmt.Errorf("failed to stop build: %w", err)
	}

	topic := fmt.Sprintf("/otp-builder/agent/%s", s.agentID)
	if err := s.publisher.Publish(topic, false, payload); err != nil {
		return fmt.Errorf("failed to publish stop build message: %w", err)
	}

	if err := s.repo.UpdateBuildStatus(ctx, repository.UpdateBuildStatusParams{
		ID:      build.ID,
		User:    user,
		Tenant:  tenant,
		Column4: repository.BuildStatus("STOPPED"),
		Logs:    &build.Logs,
	}); err != nil {
		s.logger.Errorf("Failed to update build %d status to STOPPED: %v", build.ID, err)
	}

	s.logger.Infof("Build %d stopped", build.ID)
	return nil
}

func (s *BuildService) initStatusSubscription() error {
	statusTopic := fmt.Sprintf("/otp-builder/agent/%s/build/status", s.agentID)
	return s.publisher.Subscribe(statusTopic, func(_ pahomqtt.Client, msg pahomqtt.Message) {
		var statusMsg struct {
			BuildID int32  `json:"buildId"`
			User    string `json:"user"`
			Tenant  string `json:"tenant"`
			Status  string `json:"status"`
			Logs    string `json:"logs"`
		}
		if err := json.Unmarshal(msg.Payload(), &statusMsg); err != nil {
			s.logger.Errorf("invalid build status message: %v", err)
			return
		}

		s.mu.Lock()
		cbs := s.callbacks[statusMsg.BuildID]
		s.mu.Unlock()

		for _, cb := range cbs {
			cb(string(msg.Payload()))
		}

		// also update DB
		if err := s.repo.UpdateBuildStatus(context.Background(), repository.UpdateBuildStatusParams{
			ID:      statusMsg.BuildID,
			User:    statusMsg.User,
			Tenant:  statusMsg.Tenant,
			Column4: repository.BuildStatus(statusMsg.Status),
			Logs:    &statusMsg.Logs,
		}); err != nil {
			s.logger.Errorf("Failed to update build %d: %v", statusMsg.BuildID, err)
		}
	})
}
