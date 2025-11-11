package repository

import (
	"maas-go/internal/notification-manager/model"

	"github.com/jackc/pgx/v5/pgtype"
)

type UserTokenDao struct {
	UserToken
}

func (dao *UserTokenDao) FromModel(m *model.UserToken) error {
	dao.User = m.User
	dao.Tenant = m.Tenant
	dao.Token = m.Token
	dao.Platform = m.Platform
	dao.CreatedAt = pgtype.Timestamp{Time: m.CreatedAt, Valid: true}
	return nil
}

func (dao *UserTokenDao) ToModel() (*model.UserToken, error) {
	return &model.UserToken{
		User:      dao.User,
		Tenant:    dao.Tenant,
		Token:     dao.Token,
		Platform:  dao.Platform,
		CreatedAt: dao.CreatedAt.Time,
	}, nil
}
