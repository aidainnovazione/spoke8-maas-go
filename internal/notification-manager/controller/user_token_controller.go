package controller

import (
	"context"
	"maas-go/internal/notification-manager/dtos"
	"maas-go/internal/notification-manager/proto/pb"
	"maas-go/internal/notification-manager/service"
	"maas-go/pkg/authz"
	"maas-go/pkg/logger"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type UserTokenController struct {
	pb.UnimplementedUserTokenServiceServer
	userTokenService *service.UserTokenService
	logger           logger.Logger
}

func NewUserTokenController(userTokenService *service.UserTokenService, logger logger.Logger) *UserTokenController {
	return &UserTokenController{
		userTokenService: userTokenService,
		logger:           logger,
	}
}

func (c *UserTokenController) CreateUserToken(ctx context.Context, req *pb.CreateUserTokenRequest) (*pb.CreateUserTokenResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	dto := &dtos.UserTokenDTO{
		UserToken: &pb.UserToken{
			User:     user.Username,
			Tenant:   user.Tenant,
			Token:    req.GetToken(),
			Platform: req.GetPlatform(),
		},
	}

	createdModel, err := c.userTokenService.CreateUserToken(ctx, *dto.ToModel())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create user token: %v", err)
	}

	var createdDTO dtos.UserTokenDTO
	if err := createdDTO.FromModel(createdModel); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to convert user token")
	}

	return &pb.CreateUserTokenResponse{
		UserToken: createdDTO.UserToken,
	}, nil
}

func (c *UserTokenController) ListUserTokens(ctx context.Context, req *pb.ListUserTokensRequest) (*pb.ListUserTokensResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	tokens, err := c.userTokenService.ListUserTokens(ctx, user.Username, user.Tenant, req.GetLimit())
	if err != nil {
		c.logger.Errorf("ListUserTokens failed: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to list user tokens: %v", err)
	}

	var pbTokens []*pb.UserToken
	for _, t := range tokens {
		var dto dtos.UserTokenDTO
		if err := dto.FromModel(&t); err != nil {
			c.logger.Warnf("Skipping token conversion: %v", err)
			continue
		}
		pbTokens = append(pbTokens, dto.UserToken)
	}

	return &pb.ListUserTokensResponse{
		Tokens: pbTokens,
	}, nil
}

func (c *UserTokenController) DeleteAllUserTokens(ctx context.Context, _ *emptypb.Empty) (*pb.DeleteAllUserTokensResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	err = c.userTokenService.DeleteAllUserTokens(ctx, user.Username, user.Tenant)
	if err != nil {
		c.logger.Errorf("DeleteAllUserTokens failed: %v", err)
		return &pb.DeleteAllUserTokensResponse{Success: false}, status.Errorf(codes.Internal, "failed to delete tokens: %v", err)
	}

	return &pb.DeleteAllUserTokensResponse{Success: true}, nil
}
