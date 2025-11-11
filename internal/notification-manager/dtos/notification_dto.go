package dtos

import (
	"maas-go/internal/notification-manager/model"
	"maas-go/internal/notification-manager/proto/pb"

	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type NotificationDTO struct {
	*pb.Notification
}

func (dto *NotificationDTO) FromModel(m *model.Notification) error {
	var pbData *structpb.Struct
	if m.Data != nil {
		var err error
		pbData, err = structpb.NewStruct(m.Data)
		if err != nil {
			return err
		}
	}

	dto.Notification = &pb.Notification{
		Id:        m.ID,
		User:      m.User,
		Tenant:    m.Tenant,
		Title:     m.Title,
		Body:      m.Body,
		Data:      pbData,
		IsRead:    m.IsRead,
		CreatedAt: timestamppb.New(m.CreatedAt),
	}
	return nil
}

func (dto *NotificationDTO) ToModel() *model.Notification {
	var modelData map[string]interface{}
	if dto.Data != nil {
		modelData = dto.Data.AsMap()
	}

	return &model.Notification{
		ID:        dto.Id,
		User:      dto.User,
		Tenant:    dto.Tenant,
		Title:     dto.Title,
		Body:      dto.Body,
		Data:      modelData,
		IsRead:    dto.IsRead,
		CreatedAt: dto.CreatedAt.AsTime(),
	}
}
