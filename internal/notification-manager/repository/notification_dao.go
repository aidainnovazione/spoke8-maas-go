package repository

import (
	"encoding/json"
	"maas-go/internal/notification-manager/model"

	"github.com/jackc/pgx/v5/pgtype"
)

type NotificationDao struct {
	Notification
}

func (dao *NotificationDao) FromModel(m *model.Notification) error {
	dao.ID = m.ID
	dao.User = m.User
	dao.Tenant = m.Tenant
	dao.Title = m.Title
	dao.Body = m.Body
	dao.IsRead = pgtype.Bool{Bool: m.IsRead, Valid: true}
	dao.CreatedAt = pgtype.Timestamp{Time: m.CreatedAt, Valid: true}

	if m.Data != nil {
		b, err := json.Marshal(m.Data)
		if err != nil {
			return err
		}
		dao.Data = b
	}

	return nil
}

func (dao *NotificationDao) ToModel() (*model.Notification, error) {
	var data map[string]interface{}
	if len(dao.Data) > 0 {
		if err := json.Unmarshal(dao.Data, &data); err != nil {
			return nil, err
		}
	} else {
		data = make(map[string]interface{})
	}

	return &model.Notification{
		ID:        dao.ID,
		User:      dao.User,
		Tenant:    dao.Tenant,
		Title:     dao.Title,
		Body:      dao.Body,
		Data:      data,
		IsRead:    dao.IsRead.Bool,
		CreatedAt: dao.CreatedAt.Time,
	}, nil
}
