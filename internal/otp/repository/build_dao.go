package repository

import (
	"maas-go/internal/otp/model"
	"time"
)

type BuildDao struct {
	Build
}

func (dao *BuildDao) FromModel(m *model.Build) {
	dao.ID = m.ID
	dao.Name = m.Name
	dao.StartDate = &m.StartDate
	dao.EndDate = &m.EndDate
	dao.Status = BuildStatus(m.Status)
	dao.Logs = &m.Logs
	dao.CreatedAt = m.CreatedAt
	dao.UpdatedAt = m.UpdatedAt
	dao.User = m.User
	dao.Tenant = m.Tenant
}

func (dao *BuildDao) ToModel() model.Build {
	var startDate, endDate time.Time
	if dao.StartDate != nil {
		startDate = *dao.StartDate
	}
	if dao.EndDate != nil {
		endDate = *dao.EndDate
	}

	status := model.Status(dao.Status)

	var errMsg string
	if dao.Logs != nil {
		errMsg = *dao.Logs
	} else {
		errMsg = ""
	}

	return model.Build{
		ID:        dao.ID,
		Name:      dao.Name,
		StartDate: startDate,
		EndDate:   endDate,
		Status:    status,
		Logs:      errMsg,
		CreatedAt: dao.CreatedAt,
		UpdatedAt: dao.UpdatedAt,
		User:      dao.User,
		Tenant:    dao.Tenant,
	}
}
