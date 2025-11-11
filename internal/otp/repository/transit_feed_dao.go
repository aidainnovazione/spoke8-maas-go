package repository

import "maas-go/internal/otp/model"

// TransitFeedDao wraps the DB TransitFeed for conversion
type TransitFeedDao struct {
	TransitFeed
}

func (dao *TransitFeed) FromModel(m *model.TransitFeed) {
	dao.ID = m.ID
	dao.Feedid = m.FeedId
	dao.Snapshoturl = m.SnapshotURL
	dao.Type = m.Type
	dao.Region = m.Region
	dao.CreatedAt = m.CreatedAt
	dao.UpdatedAt = m.UpdatedAt
	dao.User = m.User
	dao.Tenant = m.Tenant
}

func (dao *TransitFeedDao) ToModel() model.TransitFeed {
	return model.TransitFeed{
		ID:          dao.ID,
		FeedId:      dao.Feedid,
		SnapshotURL: dao.Snapshoturl,
		Type:        dao.Type,
		Region:      dao.Region,
		CreatedAt:   dao.CreatedAt,
		UpdatedAt:   dao.UpdatedAt,
		User:        dao.User,
		Tenant:      dao.Tenant,
	}
}
