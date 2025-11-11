package dtos

import (
	"maas-go/internal/trip-manager/proto/pb"
	"maas-go/pkg/dsrm/models"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type TripDTO struct {
	*pb.Trip
}

func (dto *TripDTO) FromModel(m *models.Trip) error {
	if m == nil {
		dto.Trip = nil
		return nil
	}

	servizi := make([]*pb.ComplementaryService, len(m.ComplementaryServices))
	for i, s := range m.ComplementaryServices {
		servizi[i] = &pb.ComplementaryService{
			ComplementaryServiceProgressiveId: s.ComplementaryServiceProgressiveId,
			Description:                       s.Description,
			FareType:                          s.FareType,
			PaymentType:                       s.PaymentType,
			Cost:                              s.Cost,
			Position:                          s.Position,
			StartTimestamp:                    timestamppb.New(s.StartTimestamp),
			EndTimestamp:                      timestamppb.New(s.StartTimestamp),
		}
	}

	gruppi := make([]*pb.RouteGroup, len(m.RouteGroups))
	for i, g := range m.RouteGroups {
		tratte := make([]*pb.Routes, len(g.Routes))
		for j, t := range g.Routes {
			tratta := &pb.Routes{
				AlertThreshold:   t.AlertThreshold,
				ProgressiveLegId: t.ProgressiveLegId,
			}

			// Only set NetexLeg if it contains meaningful data
			if t.NetexLeg.LineId != "" {
				tratta.NetexLeg = &pb.NetexLeg{
					VehicleId:  t.NetexLeg.VehicleId,
					RideId:     t.NetexLeg.RideId,
					OperatorId: t.NetexLeg.OperatorId,
					LineId:     t.NetexLeg.LineId,
					ArrivalStop: &pb.StopTime{
						Id:                 t.NetexLeg.ArrivalStop.Id,
						ArrivalTimestamp:   timestamppb.New(t.NetexLeg.ArrivalStop.ArrivalTimestamp),
						DepartureTimestamp: timestamppb.New(t.NetexLeg.ArrivalStop.DepartureTimestamp),
					},
					DepartureStop: &pb.StopTime{
						Id:                 t.NetexLeg.DepartureStop.Id,
						ArrivalTimestamp:   timestamppb.New(t.NetexLeg.DepartureStop.ArrivalTimestamp),
						DepartureTimestamp: timestamppb.New(t.NetexLeg.DepartureStop.DepartureTimestamp),
					},
				}
			}

			// Only set SharingLeg if it contains meaningful data
			if t.SharingLeg.VehicleType != "" {
				tratta.SharingLeg = &pb.SharingLeg{
					OperatorId:         t.SharingLeg.OperatorId,
					VehicleId:          t.SharingLeg.VehicleId,
					VehicleType:        t.SharingLeg.VehicleType,
					DepartureTimestamp: timestamppb.New(t.SharingLeg.DepartureTimestamp),
					StationBase: &pb.SharingStationBase{
						DepartureStallId: t.SharingLeg.StationBase.DepartureStallId,
						ArrivalStallId:   t.SharingLeg.StationBase.ArrivalStallId,
					},
					DepartureCoordinates: &pb.Coordinates{
						Latitude:  t.SharingLeg.DepartureCoordinates.Latitude,
						Longitude: t.SharingLeg.DepartureCoordinates.Longitude,
					},
					DestinationCoordinates: &pb.Coordinates{
						Latitude:  t.SharingLeg.DestinationCoordinates.Latitude,
						Longitude: t.SharingLeg.DestinationCoordinates.Longitude,
					},
					Parking: &pb.SharingParking{
						DepartureFacilityRefId: t.SharingLeg.Parking.DepartureFacilityRefId,
						ArrivalFacilityRefId:   t.SharingLeg.Parking.ArrivalFacilityRefId,
						DepartureCoordinates: &pb.Coordinates{
							Latitude:  t.SharingLeg.Parking.DepartureCoordinates.Latitude,
							Longitude: t.SharingLeg.Parking.DepartureCoordinates.Longitude,
						},
						ArrivalCoordinates: &pb.Coordinates{
							Latitude:  t.SharingLeg.Parking.ArrivalCoordinates.Latitude,
							Longitude: t.SharingLeg.Parking.ArrivalCoordinates.Longitude,
						},
					},
				}
			}

			tratte[j] = tratta
		}

		gruppi[i] = &pb.RouteGroup{
			Fare:                     g.Fare,
			FareType:                 g.FareType,
			PaymentType:              g.PaymentType,
			ProgressiveLegIdentifier: g.ProgressiveLegIdentifier,
			Routes:                   tratte,
		}
	}

	dto.Trip = &pb.Trip{
		Id:                    m.ID,
		TripProgressiveNumber: m.TripProgressiveNumber,
		TripStatus:            m.TripStatus,
		TravelerId:            m.TravelerId,
		TravelerType:          m.TravelerType,
		NapVersion:            m.NapVersion.String,
		ServiceCost:           m.ServiceCost,
		TripStartTimestamp:    timestamppb.New(m.TripStartTimestamp),
		TripEndTimestamp:      nil,
		ComplementaryServices: servizi,
		RouteGroups:           gruppi,
	}

	if m.TripEndTimestamp != nil {
		dto.TripEndTimestamp = timestamppb.New(*m.TripEndTimestamp)
	}

	return nil
}

func FromModelTotripDto(m *models.Trip) (*pb.Trip, error) {
	dto := &TripDTO{}
	if err := dto.FromModel(m); err != nil {
		return nil, err
	}
	return dto.Trip, nil
}

// ToModel converts pb.Trip (wrapped in TripDTO) to models.Trip
func (dto *TripDTO) ToModel() (*models.Trip, error) {
	if dto.Trip == nil {
		return nil, nil
	}

	servizi := make([]models.ComplementaryService, len(dto.ComplementaryServices))
	for i, s := range dto.ComplementaryServices {
		servizi[i] = models.ComplementaryService{
			ComplementaryServiceProgressiveId: s.ComplementaryServiceProgressiveId,
			Description:                       s.Description,
			FareType:                          s.FareType,
			PaymentType:                       s.PaymentType,
			Cost:                              s.Cost,
			Position:                          s.Position,
			StartTimestamp:                    s.StartTimestamp.AsTime(),
			EndTimestamp:                      s.EndTimestamp.AsTime(),
		}
	}

	gruppi := make([]models.RouteGroup, len(dto.RouteGroups))
	for i, g := range dto.RouteGroups {
		tratte := make([]models.Routes, len(g.Routes))
		for j, t := range g.Routes {
			tratta := models.Routes{
				AlertThreshold:   t.AlertThreshold,
				ProgressiveLegId: t.ProgressiveLegId,
			}

			// Map NetexLeg if present
			if t.NetexLeg != nil {
				tratta.NetexLeg = models.NetexLeg{
					VehicleId:  t.NetexLeg.VehicleId,
					RideId:     t.NetexLeg.RideId,
					OperatorId: t.NetexLeg.OperatorId,
					LineId:     t.NetexLeg.LineId,
					ArrivalStop: models.StopTime{
						Id:                 t.NetexLeg.ArrivalStop.Id,
						ArrivalTimestamp:   t.NetexLeg.ArrivalStop.ArrivalTimestamp.AsTime(),
						DepartureTimestamp: t.NetexLeg.ArrivalStop.DepartureTimestamp.AsTime(),
					},
					DepartureStop: models.StopTime{
						Id:                 t.NetexLeg.DepartureStop.Id,
						ArrivalTimestamp:   t.NetexLeg.DepartureStop.ArrivalTimestamp.AsTime(),
						DepartureTimestamp: t.NetexLeg.DepartureStop.DepartureTimestamp.AsTime(),
					},
				}
			}

			// Map SharingLeg if present
			if t.SharingLeg != nil {
				tratta.SharingLeg = models.SharingLeg{
					OperatorId:         t.SharingLeg.OperatorId,
					VehicleId:          t.SharingLeg.VehicleId,
					VehicleType:        t.SharingLeg.VehicleType,
					DepartureTimestamp: t.SharingLeg.DepartureTimestamp.AsTime(),
					StationBase: models.SharingStationBase{
						DepartureStallId: t.SharingLeg.StationBase.DepartureStallId,
						ArrivalStallId:   t.SharingLeg.StationBase.ArrivalStallId,
					},
					DepartureCoordinates: models.Coordinates{
						Latitude:  t.SharingLeg.DepartureCoordinates.Latitude,
						Longitude: t.SharingLeg.DepartureCoordinates.Longitude,
					},
					DestinationCoordinates: models.Coordinates{
						Latitude:  t.SharingLeg.DestinationCoordinates.Latitude,
						Longitude: t.SharingLeg.DestinationCoordinates.Longitude,
					},
					Parking: models.SharingParking{
						DepartureFacilityRefId: t.SharingLeg.Parking.DepartureFacilityRefId,
						ArrivalFacilityRefId:   t.SharingLeg.Parking.ArrivalFacilityRefId,
						DepartureCoordinates: models.Coordinates{
							Latitude:  t.SharingLeg.Parking.DepartureCoordinates.Latitude,
							Longitude: t.SharingLeg.Parking.DepartureCoordinates.Longitude,
						},
						ArrivalCoordinates: models.Coordinates{
							Latitude:  t.SharingLeg.Parking.ArrivalCoordinates.Latitude,
							Longitude: t.SharingLeg.Parking.ArrivalCoordinates.Longitude,
						},
					},
				}
			}

			tratte[j] = tratta
		}
		gruppi[i] = models.RouteGroup{
			Fare:                     g.Fare,
			FareType:                 g.FareType,
			PaymentType:              g.PaymentType,
			ProgressiveLegIdentifier: g.ProgressiveLegIdentifier,
			Routes:                   tratte,
		}
	}

	var tsFine *time.Time
	if dto.TripEndTimestamp != nil {
		t := dto.TripEndTimestamp.AsTime()
		tsFine = &t
	}

	return &models.Trip{
		TripProgressiveNumber: dto.TripProgressiveNumber,
		TripStatus:            dto.TripStatus,
		TravelerId:            dto.TravelerId,
		TravelerType:          dto.TravelerType,
		NapVersion:            pgtype.Text{String: dto.NapVersion, Valid: true},
		ServiceCost:           dto.ServiceCost,
		TripStartTimestamp:    dto.TripStartTimestamp.AsTime(),
		TripEndTimestamp:      tsFine,
		ComplementaryServices: servizi,
		RouteGroups:           gruppi,
	}, nil
}
