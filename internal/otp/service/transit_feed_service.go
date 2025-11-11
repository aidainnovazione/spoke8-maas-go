package service

import (
	"bytes"
	"context"
	"fmt"
	"maas-go/internal/otp/config"
	"maas-go/internal/otp/model"
	"maas-go/internal/otp/proto/pb"
	"maas-go/internal/otp/repository"
	"maas-go/pkg/logger"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
)

type TransitFeedService struct {
	repo        *repository.Queries
	minioClient *minio.Client
	logger      logger.Logger
}

func NewTransitFeedService(repo *repository.Queries, client *minio.Client, logger logger.Logger) *TransitFeedService {
	return &TransitFeedService{repo: repo, minioClient: client, logger: logger}
}

func (s *TransitFeedService) CreateTransitFeed(ctx context.Context, feed model.TransitFeed, user string, tenant string) (*model.TransitFeed, error) {
	created, err := s.repo.CreateTransitFeed(ctx, repository.CreateTransitFeedParams{
		Feedid:      feed.FeedId,
		Snapshoturl: feed.SnapshotURL,
		Type:        feed.Type,
		Region:      feed.Region,
		User:        user,
		Tenant:      tenant,
	})
	if err != nil {
		return nil, err
	}

	tf := repository.TransitFeed{
		ID:          created.ID,
		Feedid:      created.Feedid,
		Snapshoturl: created.Snapshoturl,
		Type:        created.Type,
		Region:      created.Region,
	}

	dao := &repository.TransitFeedDao{TransitFeed: tf}
	result := dao.ToModel()
	return &result, nil
}

func (s *TransitFeedService) CreateMultiTransitFeeds(ctx context.Context, feeds []model.TransitFeed) ([]model.TransitFeed, error) {
	now := time.Now()
	feedIds := make([]string, len(feeds))
	snapshotUrls := make([]string, len(feeds))
	types := make([]string, len(feeds))
	regions := make([]string, len(feeds))
	createdAts := make([]time.Time, len(feeds))
	updatedAts := make([]time.Time, len(feeds))
	Users := make([]string, len(feeds))
	tenants := make([]string, len(feeds))

	for i, feed := range feeds {
		feedIds[i] = feed.FeedId
		snapshotUrls[i] = feed.SnapshotURL
		types[i] = feed.Type
		regions[i] = feed.Region
		createdAts[i] = now
		updatedAts[i] = now
		Users[i] = feed.User
		tenants[i] = feed.Tenant
	}

	created, err := s.repo.CreateMultiTransitFeeds(ctx, repository.CreateMultiTransitFeedsParams{
		FeedIds:      feedIds,
		SnapshotUrls: snapshotUrls,
		Types:        types,
		Regions:      regions,
		CreatedAts:   createdAts,
		Updated:      updatedAts,
		Users:        Users,
		Tenants:      tenants,
	})
	if err != nil {
		return nil, err
	}

	result := make([]model.TransitFeed, 0, len(created))
	for _, row := range created {
		tf := repository.TransitFeed{
			ID:          row.ID,
			Feedid:      row.Feedid,
			Snapshoturl: row.Snapshoturl,
			Type:        row.Type,
			Region:      row.Region,
		}
		dao := &repository.TransitFeedDao{TransitFeed: tf}
		result = append(result, dao.ToModel())
	}
	return result, nil
}

func (s *TransitFeedService) GetTransitFeedById(ctx context.Context, id int32, user string, tenant string) (*model.TransitFeed, error) {
	feed, err := s.repo.GetTransitFeedById(ctx, repository.GetTransitFeedByIdParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}
	tf := repository.TransitFeed{
		ID:          feed.ID,
		Feedid:      feed.Feedid,
		Snapshoturl: feed.Snapshoturl,
		Type:        feed.Type,
		Region:      feed.Region,
		CreatedAt:   feed.CreatedAt,
		UpdatedAt:   feed.UpdatedAt,
		User:        feed.User,
		Tenant:      feed.Tenant,
	}
	dao := &repository.TransitFeedDao{TransitFeed: tf}
	result := dao.ToModel()
	return &result, nil
}

func (s *TransitFeedService) ListTransitFeeds(ctx context.Context, user string, tenant string) ([]model.TransitFeed, error) {
	list, err := s.repo.ListTransitFeeds(ctx, repository.ListTransitFeedsParams{
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}
	result := make([]model.TransitFeed, 0, len(list))
	for _, tf := range list {
		transit := repository.TransitFeed{
			ID:          tf.ID,
			Feedid:      tf.Feedid,
			Snapshoturl: tf.Snapshoturl,
			Type:        tf.Type,
			Region:      tf.Region,
			CreatedAt:   tf.CreatedAt,
			UpdatedAt:   tf.UpdatedAt,
			User:        tf.User,
			Tenant:      tf.Tenant,
		}
		dao := &repository.TransitFeedDao{TransitFeed: transit}
		result = append(result, dao.ToModel())
	}
	return result, nil
}

func (s *TransitFeedService) UpdateTransitFeed(ctx context.Context, feed model.TransitFeed, user string, tenant string) (*model.TransitFeed, error) {
	updated, err := s.repo.UpdateTransitFeed(ctx, repository.UpdateTransitFeedParams{
		ID:          feed.ID,
		Feedid:      feed.FeedId,
		Snapshoturl: feed.SnapshotURL,
		Type:        feed.Type,
		Region:      feed.Region,
		User:        user,
		Tenant:      tenant,
	})
	if err != nil {
		return nil, err
	}

	dao := &repository.TransitFeedDao{TransitFeed: updated}
	result := dao.ToModel()
	return &result, nil
}

func (s *TransitFeedService) DeleteTransitFeed(ctx context.Context, id int32, user string, tenant string) error {
	feed, err := s.repo.GetTransitFeedById(ctx, repository.GetTransitFeedByIdParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return fmt.Errorf("failed to fetch feed: %v", err)
	}

	snapshotURL := feed.Snapshoturl
	if snapshotURL != "" {
		parsedURL, err := url.Parse(snapshotURL)
		if err == nil && parsedURL.Host == fmt.Sprintf("%s:%d", config.AppConfig.Minio.Host, config.AppConfig.Minio.Port) {
			objectName := strings.TrimPrefix(parsedURL.Path, fmt.Sprintf("/%s/", tenant))

			err = s.minioClient.RemoveObject(ctx, tenant, objectName, minio.RemoveObjectOptions{})
			if err != nil {
				s.logger.Errorf("failed to delete object from MinIO (%s/%s): %v", tenant, objectName, err)
			}
		}
	}

	return s.repo.DeleteTransitFeed(ctx, repository.DeleteTransitFeedParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
}

func (s *TransitFeedService) UploadTransitFeedFile(ctx context.Context, file pb.File, feedID, feedType, region, tenant, user string) (string, error) {
	if file.Filename == "" || len(file.Content) == 0 {
		return "", fmt.Errorf("file content is empty")
	}

	bucketName := tenant
	objectName := fmt.Sprintf("sources/%s_%s", feedID, filepath.Base(file.Filename))

	minioClient := s.minioClient

	// 1. Create bucket if it doesn't exist
	exists, err := minioClient.BucketExists(ctx, bucketName)
	if err != nil {
		s.logger.Errorf("failed to check if bucket exists (%s): %v", bucketName, err)
		return "", fmt.Errorf("failed to check bucket: %v", err)
	}
	if !exists {
		if err := minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{}); err != nil {
			s.logger.Errorf("failed to create bucket: %w", err)
			return "", fmt.Errorf("failed to create bucket: %w", err)
		}

		// Apply default public-read policy (only once, on creation)
		policy := config.AppConfig.Minio.PublicReadPolicy(bucketName)
		if err := minioClient.SetBucketPolicy(ctx, bucketName, policy); err != nil {
			s.logger.Errorf("failed to set bucket policy: %w", err)
			return "", fmt.Errorf("failed to set bucket policy: %w", err)
		}
	}

	// 2. Upload file
	_, err = minioClient.PutObject(
		ctx,
		bucketName,
		objectName,
		bytes.NewReader(file.Content),
		int64(len(file.Content)),
		minio.PutObjectOptions{
			ContentType: file.ContentType,
		},
	)
	if err != nil {
		s.logger.Errorf("failed to upload file (%s/%s): %v", bucketName, objectName, err)
		return "", fmt.Errorf("failed to upload file: %v", err)
	}

	// 3. Generate URL for download
	scheme := "http"
	if config.AppConfig.Minio.UseSSL {
		scheme = "https"
	}
	publicURL := fmt.Sprintf("%s://%s:%d/%s/%s",
		scheme,
		config.AppConfig.Minio.Host,
		config.AppConfig.Minio.Port,
		bucketName,
		objectName,
	)

	// 4. Save record in DB
	createdFeed, err := s.repo.CreateTransitFeed(ctx, repository.CreateTransitFeedParams{
		Feedid:      feedID,
		Snapshoturl: publicURL,
		Type:        feedType,
		Region:      region,
		User:        user,
		Tenant:      tenant,
	})
	if err != nil {
		s.logger.Errorf("failed to save transit feed in DB: %v", err)
		return "", fmt.Errorf("failed to save transit feed in DB: %v", err)
	}

	// Return object path or feed info
	return createdFeed.Snapshoturl, nil
}
