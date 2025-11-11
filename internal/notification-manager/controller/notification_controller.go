package controller

import (
	"context"
	"log"
	"maas-go/internal/notification-manager/dtos"
	"maas-go/internal/notification-manager/proto/pb"
	"maas-go/internal/notification-manager/service"
	"maas-go/pkg/authz"
	"maas-go/pkg/logger"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type NotificationController struct {
	pb.UnimplementedNotificationServiceServer
	notificationService *service.NotificationService
	logger              logger.Logger
}

func NewNotificationController(notificationService *service.NotificationService, logger logger.Logger) *NotificationController {
	return &NotificationController{
		notificationService: notificationService,
		logger:              logger,
	}
}

func (c *NotificationController) CreateNotification(ctx context.Context, req *pb.CreateNotificationRequest) (*pb.CreateNotificationResponse, error) {
	dto := &dtos.NotificationDTO{Notification: &pb.Notification{
		User:   req.GetUser(),
		Tenant: req.GetTenant(),
		Title:  req.GetTitle(),
		Body:   req.GetBody(),
		Data:   req.GetData(),
	}}

	createdModel, err := c.notificationService.CreateNotification(ctx, *dto.ToModel())
	if err != nil {
		c.logger.Errorf("CreateNotification failed: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to create notification: %v", err)
	}

	var createdDTO dtos.NotificationDTO
	if err := createdDTO.FromModel(createdModel); err != nil {
		c.logger.Errorf("CreateNotification DTO conversion failed: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to convert notification")
	}

	return &pb.CreateNotificationResponse{
		Notification: createdDTO.Notification,
	}, nil
}

func (c *NotificationController) SendPushToUser(ctx context.Context, req *pb.SendPushRequest) (*pb.SendPushResponse, error) {
	m := make(map[string]string)
	if req.GetData() != nil {
		for k, v := range req.GetData().GetFields() {
			m[k] = v.GetStringValue()
		}
	}

	err := c.notificationService.SendPushToUser(
		ctx,
		req.GetUser(),
		req.GetTenant(),
		req.GetTitle(),
		req.GetBody(),
		m,
	)
	if err != nil {
		c.logger.Errorf("SendPushToUser failed: %v", err)
		return &pb.SendPushResponse{Success: false}, status.Errorf(
			codes.Internal,
			"failed to send push: %v", err,
		)
	}

	return &pb.SendPushResponse{Success: true}, nil
}

func (c *NotificationController) ListNotifications(ctx context.Context, req *pb.ListNotificationsRequest) (*pb.ListNotificationsResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	notifications, err := c.notificationService.ListNotifications(ctx, user.Username, user.Tenant, req.GetLimit(), req.GetOffset())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list notifications: %v", err)
	}

	var protos []*pb.Notification
	for _, n := range notifications {
		var dto dtos.NotificationDTO
		if err := dto.FromModel(&n); err == nil {
			protos = append(protos, dto.Notification)
		}
	}

	return &pb.ListNotificationsResponse{Notifications: protos}, nil
}

func (c *NotificationController) GetNotification(ctx context.Context, req *pb.GetNotificationRequest) (*pb.GetNotificationResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("GetNotification error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	log.Printf("Looking for notification id=%d, user=%q, tenant=%q", req.GetId(), user.Username, user.Tenant)

	n, err := c.notificationService.GetNotification(ctx, req.GetId(), user.Username, user.Tenant)
	if err != nil {
		c.logger.Errorf("GetNotification failed: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to get notification: %v", err)
	}

	var dto dtos.NotificationDTO
	if err := dto.FromModel(n); err != nil {
		c.logger.Errorf("GetNotification DTO conversion failed: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to convert notification")
	}

	return &pb.GetNotificationResponse{
		Notification: dto.Notification,
	}, nil
}

func (c *NotificationController) MarkNotificationRead(ctx context.Context, req *pb.MarkNotificationReadRequest) (*pb.MarkNotificationReadResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("MarkNotificationRead error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	err = c.notificationService.MarkNotificationRead(ctx, req.GetId(), user.Username, user.Tenant)
	if err != nil {
		c.logger.Errorf("MarkNotificationRead failed: %v", err)
		return &pb.MarkNotificationReadResponse{Success: false}, status.Errorf(codes.Internal, "failed to mark notification as read: %v", err)
	}

	return &pb.MarkNotificationReadResponse{Success: true}, nil
}

func (c *NotificationController) DeleteNotification(ctx context.Context, req *pb.DeleteNotificationRequest) (*pb.DeleteNotificationResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("DeleteNotification error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	err = c.notificationService.DeleteNotification(ctx, req.GetId(), user.Username, user.Tenant)
	if err != nil {
		c.logger.Errorf("DeleteNotification failed: %v", err)
		return &pb.DeleteNotificationResponse{Success: false}, status.Errorf(
			codes.Internal,
			"failed to delete notification: %v",
			err,
		)
	}

	return &pb.DeleteNotificationResponse{Success: true}, nil
}
