package repository

import (
	"maas-go/internal/otp/model"

	"github.com/jackc/pgx/v5/pgtype"
)

type InstanceDao struct {
	Instance
}

func (dao *InstanceDao) FromModel(m *model.Instance) {
	dao.ID = m.ID
	dao.Name = m.Name
	dao.Status = InstanceStatus(m.Status)
	dao.Error = pgtype.Text{String: m.Error, Valid: true}
	dao.CreatedAt = m.CreatedAt
	dao.UpdatedAt = m.UpdatedAt
	dao.User = m.User
	dao.Tenant = m.Tenant
}

func (dao *InstanceDao) ToModel() model.Instance {
	return model.Instance{
		ID:        dao.ID,
		Name:      dao.Name,
		Status:    model.Status(dao.Status),
		Error:     dao.Error.String,
		CreatedAt: dao.CreatedAt,
		UpdatedAt: dao.UpdatedAt,
		User:      dao.User,
		Tenant:    dao.Tenant,
	}
}
