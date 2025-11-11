package repository

import (
	"maas-go/internal/trip-manager/models"

	"github.com/jackc/pgx/v5/pgtype"
)

type SearchDao struct {
	Search
}

func (dao *SearchDao) FromModel(m *models.TripSearch, user string) {
	dao.OriginLocationID = m.Origin.LocationID
	dao.OriginLat = m.Origin.Lat
	dao.OriginLon = m.Origin.Lon
	dao.OriginDisplayName = m.Origin.DisplayName

	dao.DestinationLocationID = m.Destination.LocationID
	dao.DestinationLat = m.Destination.Lat
	dao.DestinationLon = m.Destination.Lon
	dao.DestinationDisplayName = m.Destination.DisplayName

	dao.TripType = m.TripType
	dao.Date = pgtype.Timestamp{Time: m.Date, Valid: true}
	dao.Time = pgtype.Timestamp{Time: m.Time, Valid: true}
	dao.Mode = m.Mode
	dao.SearchedAt = pgtype.Timestamp{Time: m.SearchedAt, Valid: true}
	dao.User = user
	dao.Tenant = m.Tenant
}

func (dao *SearchDao) ToModel() *models.TripSearch {
	return &models.TripSearch{
		Origin: models.Location{
			LocationID:  dao.OriginLocationID,
			Lat:         dao.OriginLat,
			Lon:         dao.OriginLon,
			DisplayName: dao.OriginDisplayName,
		},
		Destination: models.Location{
			LocationID:  dao.DestinationLocationID,
			Lat:         dao.DestinationLat,
			Lon:         dao.DestinationLon,
			DisplayName: dao.DestinationDisplayName,
		},
		TripType:   dao.TripType,
		Date:       dao.Date.Time,
		Time:       dao.Time.Time,
		Mode:       dao.Mode,
		SearchedAt: dao.SearchedAt.Time,
		User:       dao.User,
		Tenant:     dao.Tenant,
	}
}
