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

type BuildController struct {
	pb.UnimplementedOTPBuilderServiceServer
	service *service.BuildService
}

func NewBuildController(service *service.BuildService) *BuildController {
	return &BuildController{service: service}
}

func (c *BuildController) CreateBuild(ctx context.Context, req *pb.BuildConfig) (*pb.BuildResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	var feeds []model.TransitFeed
	for _, tf := range req.GetTransitFeeds() {
		feeds = append(feeds, *(&dtos.TransitFeedDto{TransitFeed: tf}).ToModel())
	}

	m := model.Build{
		Name:         req.GetName(),
		TransitFeeds: feeds,
		User:         user.Username,
		Tenant:       user.Tenant,
	}

	created, err := c.service.CreateBuild(ctx, m, user.Username, user.Tenant)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	var dto dtos.BuildDto
	_ = dto.FromModel(created)

	return &pb.BuildResponse{
		Message: "Build created successfully",
	}, nil
}

func (c *BuildController) GetBuild(ctx context.Context, req *pb.BuildRequest) (*pb.BuildResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	build, err := c.service.GetBuildById(ctx, req.GetId(), user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "build not found: %v", err)
	}

	var dto dtos.BuildDto
	_ = dto.FromModel(build)

	return &pb.BuildResponse{
		Message: "Build fetched succesfully",
		Build:   dto.Build,
	}, nil
}

func (c *BuildController) ListBuilds(ctx context.Context, req *emptypb.Empty) (*pb.ListBuildsResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	var builds []model.Build

	builds, err = c.service.ListBuilds(ctx, user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list builds: %v", err)
	}

	var protoBuilds []*pb.Build
	for _, build := range builds {
		var dto dtos.BuildDto
		_ = dto.FromModel(&build)
		protoBuilds = append(protoBuilds, dto.Build)
	}

	return &pb.ListBuildsResponse{
		Builds:  protoBuilds,
		Message: "Builds retrieved succesfully",
	}, nil
}

func (c *BuildController) UpdateBuild(ctx context.Context, req *pb.UpdateBuildRequest) (*pb.BuildResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	dto := dtos.BuildDto{Build: req.GetBuild()}
	modelBuild := dto.ToModel()
	modelBuild.User = user.Username
	modelBuild.Tenant = user.Tenant

	updatedBuild, err := c.service.UpdateBuild(ctx, *modelBuild, user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update build: %v", err)
	}

	var updatedDto dtos.BuildDto
	_ = updatedDto.FromModel(updatedBuild)

	return &pb.BuildResponse{
		Build:   updatedDto.Build,
		Message: "Build updated successfully",
	}, nil
}

func (c *BuildController) DeleteBuild(ctx context.Context, req *pb.DeleteBuildRequest) (*pb.DeleteBuildResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	if err := c.service.DeleteBuild(ctx, req.GetId(), user.Username, user.Tenant); err != nil {
		return nil, status.Errorf(codes.Internal, "delete failed: %v", err)
	}

	return &pb.DeleteBuildResponse{
		Message: "Build deleted successfully",
	}, nil
}

func (c *BuildController) StartBuild(ctx context.Context, req *pb.StartBuildRequest) (*pb.BuildResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	build, err := c.service.GetBuildById(ctx, req.GetId(), user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "build not found: %v", err)
	}

	if err := c.service.StartBuild(ctx, *build, user.Username, user.Tenant); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to start build: %v", err)
	}

	updatedBuild, err := c.service.GetBuildById(ctx, req.GetId(), user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to fetch updated build: %v", err)
	}

	var dto dtos.BuildDto
	_ = dto.FromModel(updatedBuild)

	return &pb.BuildResponse{
		Build:   dto.Build,
		Message: "StartBuild message published",
	}, nil
}

func (c *BuildController) StopBuild(ctx context.Context, req *pb.StopBuildRequest) (*pb.BuildResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	build, err := c.service.GetBuildById(ctx, req.GetId(), user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "build not found: %v", err)
	}

	if err := c.service.StopBuild(ctx, *build, user.Username, user.Tenant); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to stop build: %v", err)
	}

	updatedBuild, err := c.service.GetBuildById(ctx, req.GetId(), user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to fetch updated build: %v", err)
	}

	var dto dtos.BuildDto
	_ = dto.FromModel(updatedBuild)

	return &pb.BuildResponse{
		Build:   dto.Build,
		Message: "StopBuild message published",
	}, nil
}
