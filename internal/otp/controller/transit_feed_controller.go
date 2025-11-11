package controller

import (
	"context"
	"maas-go/internal/otp/dtos"
	"maas-go/internal/otp/model"
	"maas-go/internal/otp/proto/pb"
	"maas-go/internal/otp/service"
	"maas-go/pkg/authz"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type TransitFeedController struct {
	pb.UnimplementedTransitFeedServiceServer
	service *service.TransitFeedService
}

func NewTransitFeedController(service *service.TransitFeedService) *TransitFeedController {
	return &TransitFeedController{service: service}
}

// CreateTransitFeed
func (c *TransitFeedController) CreateTransitFeed(ctx context.Context, req *pb.CreateTransitFeedRequest) (*pb.CreateTransitFeedResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	dto := dtos.TransitFeedDto{TransitFeed: req.GetTransitFeed()}
	modelFeed := dto.ToModel()
	modelFeed.User = user.Username
	modelFeed.Tenant = user.Tenant

	_, err = c.service.CreateTransitFeed(ctx, *modelFeed, user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create feed: %v", err)
	}

	return &pb.CreateTransitFeedResponse{
		Message: "Transit feed created successfully",
		Code:    0,
	}, nil
}

// CreateMultiTransitFeeds
func (c *TransitFeedController) CreateMultiTransitFeed(ctx context.Context, req *pb.CreateMultiTransitFeedRequest) (*pb.CreateMultiTransitFeedResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	var feeds []model.TransitFeed
	for _, tf := range req.GetTransitFeeds() {
		dto := dtos.TransitFeedDto{TransitFeed: tf}
		modelFeed := dto.ToModel()
		modelFeed.User = user.Username
		modelFeed.Tenant = user.Tenant
		feeds = append(feeds, *modelFeed)
	}

	_, err = c.service.CreateMultiTransitFeeds(ctx, feeds)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "batch create failed: %v", err)
	}

	return &pb.CreateMultiTransitFeedResponse{
		Message: "Transit feeds created successfully",
		Code:    0,
	}, nil
}

// GetTransitFeedById
func (c *TransitFeedController) GetTransitFeedById(ctx context.Context, req *pb.GetTransitFeedByIdRequest) (*pb.TransitFeedResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	feed, err := c.service.GetTransitFeedById(ctx, req.GetId(), user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "transit feed not found: %v", err)
	}

	return &pb.TransitFeedResponse{
		Message:     "Transit feed fetched successfully",
		Code:        0,
		TransitFeed: dtos.FromModelToProto(feed),
	}, nil
}

// ListTransitFeeds
func (c *TransitFeedController) ListTransitFeed(ctx context.Context, req *pb.ListTransitFeedRequest) (*pb.ListTransitFeedResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	var feeds []model.TransitFeed

	if req.GetId() != 0 {
		feed, err := c.service.GetTransitFeedById(ctx, req.GetId(), user.Username, user.Tenant)
		if err != nil {
			return nil, status.Errorf(codes.NotFound, "feed not found: %v", err)
		}
		feeds = append(feeds, *feed)
	} else {
		feeds, err = c.service.ListTransitFeeds(ctx, user.Username, user.Tenant)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to list feeds: %v", err)
		}
	}

	var protoFeeds []*pb.TransitFeed
	for _, feed := range feeds {
		protoFeeds = append(protoFeeds, dtos.FromModelToProto(&feed))
	}

	return &pb.ListTransitFeedResponse{
		Message:      "Feeds retrieved successfully",
		Code:         0,
		TransitFeeds: protoFeeds,
	}, nil
}

func (c *TransitFeedController) UpdateTransitFeed(ctx context.Context, req *pb.UpdateTransitFeedRequest) (*pb.UpdateTransitFeedResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	dto := dtos.TransitFeedDto{TransitFeed: req.GetTransitFeed()}
	modelFeed := dto.ToModel()
	modelFeed.ID = req.GetId()
	modelFeed.User = user.Username
	modelFeed.Tenant = user.Tenant

	_, err = c.service.UpdateTransitFeed(ctx, *modelFeed, user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update feed: %v", err)
	}

	return &pb.UpdateTransitFeedResponse{
		Message: "Transit feed updated successfully",
		Code:    0,
	}, nil
}

// DeleteTransitFeed
func (c *TransitFeedController) DeleteTransitFeed(ctx context.Context, req *pb.DeleteTransitFeedRequest) (*emptypb.Empty, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	if err := c.service.DeleteTransitFeed(ctx, req.GetId(), user.Username, user.Tenant); err != nil {
		return nil, status.Errorf(codes.Internal, "delete failed: %v", err)
	}

	return &emptypb.Empty{}, nil
}

func (c *TransitFeedController) UploadFile(ctx context.Context, req *pb.TransitFeedFileRequest) (*pb.TransitFeedFileResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	snapshotURL, err := c.service.UploadTransitFeedFile(
		ctx,
		*req.GetFile(),
		req.GetFeedId(),
		req.GetType(),
		req.GetRegion(),
		user.Tenant,
		user.Username,
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to upload transit feed file: %v", err)
	}

	return &pb.TransitFeedFileResponse{
		Message:  "File uploaded successfully",
		Filename: snapshotURL,
	}, nil
}
