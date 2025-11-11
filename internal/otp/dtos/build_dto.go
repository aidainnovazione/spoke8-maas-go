package dtos

import (
	"maas-go/internal/otp/model"
	"maas-go/internal/otp/proto/pb"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type BuildDto struct {
	*pb.Build
}

func (dto *BuildDto) FromModel(m *model.Build) error {
	if m == nil {
		dto.Build = nil
		return nil
	}

	pbFeeds := make([]*pb.TransitFeed, len(m.TransitFeeds))
	for i, feed := range m.TransitFeeds {
		pbFeeds[i] = FromModelToProto(&feed)
	}

	dto.Build = &pb.Build{
		Id:             m.ID,
		Name:           m.Name,
		StartDate:      timestamppb.New(m.StartDate),
		EndDate:        timestamppb.New(m.EndDate),
		TransitFeeds:   pbFeeds,
		Status:         pb.Status(pb.Status_value[string(m.Status)]),
		Logs:           m.Logs,
		Configurations: m.Configurations,
		CreatedAt:      timestamppb.New(m.CreatedAt),
		UpdatedAt:      timestamppb.New(m.UpdatedAt),
		User:           m.User,
		Tenant:         m.Tenant,
	}

	return nil
}

func (dto *BuildDto) ToModel() *model.Build {
	if dto.Build == nil {
		return nil
	}

	feeds := make([]model.TransitFeed, len(dto.TransitFeeds))
	for i, pbFeed := range dto.TransitFeeds {
		feeds[i] = *(&TransitFeedDto{pbFeed}).ToModel()
	}

	return &model.Build{
		ID:             dto.Id,
		Name:           dto.Name,
		StartDate:      dto.StartDate.AsTime(),
		EndDate:        dto.EndDate.AsTime(),
		TransitFeeds:   feeds,
		Status:         model.Status(dto.Status.String()),
		Logs:           dto.Logs,
		Configurations: dto.Configurations,
		CreatedAt:      dto.CreatedAt.AsTime(),
		UpdatedAt:      dto.UpdatedAt.AsTime(),
		User:           dto.User,
		Tenant:         dto.Tenant,
	}
}
