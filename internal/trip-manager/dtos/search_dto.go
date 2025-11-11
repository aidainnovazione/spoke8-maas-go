package dtos

import (
	"maas-go/internal/trip-manager/models"
	"maas-go/internal/trip-manager/proto/pb"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type SearchDTO struct {
	*pb.TripSearch
}

func (dto *SearchDTO) FromModel(m *models.TripSearch) {
	dto.TripSearch = &pb.TripSearch{
		Origin: &pb.Location{
			PlaceId:     m.Origin.LocationID,
			Lat:         m.Origin.Lat,
			Lon:         m.Origin.Lon,
			DisplayName: m.Origin.DisplayName,
		},
		Destination: &pb.Location{
			PlaceId:     m.Destination.LocationID,
			Lat:         m.Destination.Lat,
			Lon:         m.Destination.Lon,
			DisplayName: m.Destination.DisplayName,
		},
		TripType:   m.TripType,
		Date:       timestamppb.New(m.Date),
		Time:       timestamppb.New(m.Time),
		Mode:       m.Mode,
		SearchedAt: timestamppb.New(m.SearchedAt),
	}
}

func (dto *SearchDTO) ToModel(pbSearch *pb.TripSearch) *models.TripSearch {
	return &models.TripSearch{
		Origin: models.Location{
			LocationID:  pbSearch.GetOrigin().GetPlaceId(),
			Lat:         pbSearch.GetOrigin().GetLat(),
			Lon:         pbSearch.GetOrigin().GetLon(),
			DisplayName: pbSearch.GetOrigin().GetDisplayName(),
		},
		Destination: models.Location{
			LocationID:  pbSearch.GetDestination().GetPlaceId(),
			Lat:         pbSearch.GetDestination().GetLat(),
			Lon:         pbSearch.GetDestination().GetLon(),
			DisplayName: pbSearch.GetDestination().GetDisplayName(),
		},
		TripType:   pbSearch.GetTripType(),
		Date:       pbSearch.GetDate().AsTime().UTC(),
		Time:       pbSearch.GetTime().AsTime().UTC(),
		Mode:       pbSearch.GetMode(),
		SearchedAt: pbSearch.GetSearchedAt().AsTime().UTC(),
	}
}
