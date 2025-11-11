package controller

import (
	"context"
	"fmt"
	"maas-go/internal/otp/dtos"
	"maas-go/internal/otp/model"
	"maas-go/internal/otp/proto/pb"
	"maas-go/internal/otp/service"
	"maas-go/pkg/authz"
	"net/http"

	"github.com/labstack/echo/v4"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type InstanceController struct {
	pb.UnimplementedInstanceServiceServer
	service *service.InstanceService
}

func NewInstanceController(service *service.InstanceService) *InstanceController {
	return &InstanceController{service: service}
}

func (c *InstanceController) CreateInstance(ctx context.Context, req *pb.InstanceRequest) (*pb.InstanceResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	var build model.Build
	if req.GetBuild() != nil {
		build = *(&dtos.BuildDto{Build: req.GetBuild()}).ToModel()
	}

	instance := model.Instance{
		Name:   req.GetName(),
		Build:  build,
		User:   user.Username,
		Tenant: user.Tenant,
	}

	created, err := c.service.CreateInstance(ctx, instance, user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create instance: %v", err)
	}

	var dto dtos.InstanceDto
	_ = dto.FromModel(created)

	return &pb.InstanceResponse{
		Message:  "Instance created successfully",
		Instance: dto.Instance,
	}, nil
}

func (c *InstanceController) GetInstance(ctx context.Context, req *pb.GetInstanceRequest) (*pb.InstanceResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	instance, err := c.service.GetInstance(ctx, req.GetId(), user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "instance not found: %v", err)
	}

	var dto dtos.InstanceDto
	_ = dto.FromModel(instance)

	return &pb.InstanceResponse{
		Message:  "Instance fetched successfully",
		Instance: dto.Instance,
	}, nil
}

func (c *InstanceController) ListInstances(ctx context.Context, req *emptypb.Empty) (*pb.ListInstancesResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	instances, err := c.service.ListInstances(ctx, user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list instances: %v", err)
	}

	var protoInstances []*pb.Instance
	for _, inst := range instances {
		var dto dtos.InstanceDto
		_ = dto.FromModel(&inst)
		protoInstances = append(protoInstances, dto.Instance)
	}

	return &pb.ListInstancesResponse{
		Instances: protoInstances,
		Message:   "Instances retrieved successfully",
	}, nil
}

func (c *InstanceController) DeleteInstance(ctx context.Context, req *pb.DeleteInstanceRequest) (*pb.DeleteinstanceResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	if err := c.service.DeleteInstance(ctx, req.GetId(), user.Username, user.Tenant); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete instance: %v", err)
	}

	return &pb.DeleteinstanceResponse{
		Message: "Instance deleted successfully",
	}, nil
}

func (c *InstanceController) StartInstance(ctx context.Context, req *pb.GetInstanceRequest) (*pb.InstanceResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	instance, err := c.service.GetInstance(ctx, req.GetId(), user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "build not found: %v", err)
	}

	updatedInstance, err := c.service.StartInstance(ctx, *instance, user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to start instance: %v", err)
	}

	var dto dtos.InstanceDto
	_ = dto.FromModel(updatedInstance)

	return &pb.InstanceResponse{
		Message:  "Instance started successfully",
		Instance: dto.Instance,
	}, nil
}

func (c *InstanceController) StopInstance(ctx context.Context, req *pb.GetInstanceRequest) (*pb.InstanceResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated user")
	}

	instance, err := c.service.GetInstance(ctx, req.GetId(), user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "build not found: %v", err)
	}

	updatedInstance, err := c.service.StopInstance(ctx, *instance, user.Username, user.Tenant)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to stop instance: %v", err)
	}

	var dto dtos.InstanceDto
	_ = dto.FromModel(updatedInstance)

	return &pb.InstanceResponse{
		Message:  "Instance stopped successfully",
		Instance: dto.Instance,
	}, nil
}

func (c *InstanceController) RedirectToInstance(ctx echo.Context) error {
	instanceName := ctx.Param("instanceName")

	prefix := fmt.Sprintf("/otpbuilder/instance/%s", instanceName)
	remainingPath := ctx.Request().URL.Path[len(prefix):]

	redirectURL, err := c.service.GetRunningInstanceTarget(ctx.Request().Context(), instanceName, remainingPath)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
	}

	return ctx.Redirect(http.StatusTemporaryRedirect, redirectURL)
}
