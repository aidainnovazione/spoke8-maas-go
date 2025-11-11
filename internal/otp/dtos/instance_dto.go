package dtos

import (
	"maas-go/internal/otp/model"
	"maas-go/internal/otp/proto/pb"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type InstanceDto struct {
	*pb.Instance
}

func (dto *InstanceDto) FromModel(m *model.Instance) error {
	if m == nil {
		dto.Instance = nil
		return nil
	}

	buildDto := &BuildDto{}
	_ = buildDto.FromModel(&m.Build)

	dto.Instance = &pb.Instance{
		Id:        m.ID,
		Name:      m.Name,
		Build:     buildDto.Build,
		Status:    pb.Status(pb.Status_value[string(m.Status)]),
		Error:     m.Error,
		CreatedAt: timestamppb.New(m.CreatedAt),
		UpdatedAt: timestamppb.New(m.UpdatedAt),
		User:      m.User,
		Tenant:    m.Tenant,
	}

	return nil
}

func (dto *InstanceDto) ToModel() *model.Instance {
	if dto.Instance == nil {
		return nil
	}

	var build model.Build
	if dto.Build != nil {
		build = *(&BuildDto{dto.Build}).ToModel()
	}

	return &model.Instance{
		ID:        dto.Id,
		Name:      dto.Name,
		Build:     build,
		Status:    model.Status(dto.Status.String()),
		Error:     dto.Error,
		CreatedAt: dto.CreatedAt.AsTime(),
		UpdatedAt: dto.UpdatedAt.AsTime(),
		User:      dto.User,
		Tenant:    dto.Tenant,
	}
}
