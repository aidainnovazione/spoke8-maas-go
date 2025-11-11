package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"maas-go/internal/notification-manager/model"
	"maas-go/internal/notification-manager/repository"

	"firebase.google.com/go/v4/messaging"
)

type NotificationService struct {
	repo      *repository.Queries
	fcmClient *messaging.Client
}

func NewNotificationService(repo *repository.Queries, fcmClient *messaging.Client) *NotificationService {
	return &NotificationService{
		repo:      repo,
		fcmClient: fcmClient,
	}
}

func (s *NotificationService) CreateNotification(ctx context.Context, notification model.Notification) (*model.Notification, error) {
	dao := &repository.NotificationDao{}
	if err := dao.FromModel(&notification); err != nil {
		return nil, err
	}

	created, err := s.repo.CreateNotification(ctx, repository.CreateNotificationParams{
		User:   dao.User,
		Tenant: dao.Tenant,
		Title:  dao.Title,
		Body:   dao.Body,
		Data:   dao.Data,
		IsRead: dao.IsRead,
	})
	if err != nil {
		return nil, err
	}

	createdDao := &repository.NotificationDao{Notification: created}
	return createdDao.ToModel()
}

func (s *NotificationService) GetNotification(ctx context.Context, id int64, user, tenant string) (*model.Notification, error) {
	found, err := s.repo.GetNotification(ctx, repository.GetNotificationParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}

	dao := &repository.NotificationDao{
		Notification: repository.Notification{
			ID:        found.ID,
			User:      found.User,
			Tenant:    found.Tenant,
			Title:     found.Title,
			Body:      found.Body,
			Data:      found.Data,
			IsRead:    found.IsRead,
			CreatedAt: found.CreatedAt,
		},
	}

	return dao.ToModel()
}

func (s *NotificationService) ListNotifications(ctx context.Context, user, tenant string, limit int32, offset int32) ([]model.Notification, error) {
	rows, err := s.repo.ListNotifications(ctx, repository.ListNotificationsParams{
		User:   user,
		Tenant: tenant,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	result := make([]model.Notification, 0, len(rows))
	for _, row := range rows {
		dao := &repository.NotificationDao{Notification: row}
		ntf, err := dao.ToModel()
		if err != nil {
			continue
		}
		result = append(result, *ntf)
	}
	return result, nil
}

func (s *NotificationService) SendPushToUser(ctx context.Context, user, tenant string, title, body string, data map[string]string) error {
	dataIface := make(map[string]interface{}, len(data))
	for k, v := range data {
		dataIface[k] = v
	}

	notif := model.Notification{
		User:   user,
		Tenant: tenant,
		Title:  title,
		Body:   body,
		Data:   dataIface,
		IsRead: false,
	}

	_, err := s.CreateNotification(ctx, notif)
	if err != nil {
		log.Printf("failed to create notification before sending push: %v", err)
		return fmt.Errorf("failed to create notification: %w", err)
	}

	tokens, err := s.repo.ListUserTokens(ctx, repository.ListUserTokensParams{
		User:   user,
		Tenant: tenant,
		Limit:  1000,
	})
	if err != nil {
		return err
	}

	var tokenStrings []string
	for _, t := range tokens {
		if t.Token != "" {
			tokenStrings = append(tokenStrings, t.Token)
		}
	}

	if len(tokenStrings) == 0 {
		return errors.New("no push tokens found for user")
	}

	msg := &messaging.MulticastMessage{
		Tokens: tokenStrings,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data: data,
		Android: &messaging.AndroidConfig{
			Priority: "high",
			Notification: &messaging.AndroidNotification{
				ChannelID: "car_pooling",
			},
		},
	}

	resp, err := s.fcmClient.SendEachForMulticast(ctx, msg)
	if err != nil {
		return err
	}

	// Clean up only bad tokens
	for i, r := range resp.Responses {
		if !r.Success {
			badToken := tokenStrings[i]
			log.Printf("FCM error for token %s: %v", badToken, r.Error)

			// Only delete tokens that are invalid or unregistered
			if messaging.IsUnregistered(r.Error) || messaging.IsInvalidArgument(r.Error) {
				_ = s.repo.DeleteUserToken(ctx, repository.DeleteUserTokenParams{
					User:   user,
					Tenant: tenant,
					Token:  badToken,
				})
			}
		}
	}

	return nil
}

func (s *NotificationService) MarkNotificationRead(ctx context.Context, id int64, user, tenant string) error {
	return s.repo.MarkNotificationRead(ctx, repository.MarkNotificationReadParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
}

func (s *NotificationService) DeleteNotification(ctx context.Context, id int64, user, tenant string) error {
	return s.repo.DeleteNotification(ctx, repository.DeleteNotificationParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
}
