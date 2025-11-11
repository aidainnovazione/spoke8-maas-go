package dtos

import (
	"maas-go/internal/otp/model"
	"maas-go/internal/otp/proto/pb"
	"time"
)

type TransitFeedDto struct {
	*pb.TransitFeed
}

func (dto *TransitFeedDto) ToModel() *model.TransitFeed {
	if dto.TransitFeed == nil {
		return nil
	}

	createdAt, _ := time.Parse(time.RFC3339, dto.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, dto.UpdatedAt)

	return &model.TransitFeed{
		ID:          dto.Id,
		FeedId:      dto.FeedId,
		SnapshotURL: dto.SnapshotURL,
		Type:        dto.Type,
		Region:      dto.Region,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
		User:        dto.User,
		Tenant:      dto.Tenant,
	}
}

func FromModelToProto(m *model.TransitFeed) *pb.TransitFeed {
	if m == nil {
		return nil
	}

	return &pb.TransitFeed{
		Id:          m.ID,
		FeedId:      m.FeedId,
		SnapshotURL: m.SnapshotURL,
		Type:        m.Type,
		Region:      m.Region,
		CreatedAt:   m.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   m.UpdatedAt.Format(time.RFC3339),
		User:        m.User,
		Tenant:      m.Tenant,
	}
}
