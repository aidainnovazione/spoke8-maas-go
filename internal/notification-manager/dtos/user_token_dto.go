package dtos

import (
	"maas-go/internal/notification-manager/model"
	"maas-go/internal/notification-manager/proto/pb"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserTokenDTO struct {
	*pb.UserToken
}

func (dto *UserTokenDTO) FromModel(m *model.UserToken) error {
	dto.UserToken = &pb.UserToken{
		User:      m.User,
		Tenant:    m.Tenant,
		Token:     m.Token,
		Platform:  m.Platform,
		CreatedAt: timestamppb.New(m.CreatedAt),
	}
	return nil
}

func (dto *UserTokenDTO) ToModel() *model.UserToken {
	return &model.UserToken{
		User:      dto.User,
		Tenant:    dto.Tenant,
		Token:     dto.Token,
		Platform:  dto.Platform,
		CreatedAt: dto.CreatedAt.AsTime(),
	}
}
