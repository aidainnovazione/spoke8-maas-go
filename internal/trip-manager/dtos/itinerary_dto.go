package dtos

import (
	"maas-go/internal/trip-manager/models"
	"maas-go/internal/trip-manager/proto/pb"
	"time"
)

type ItineraryDTO struct {
	*pb.Itinerary
}

// FromModelToDto converts a models.Itinerary to pb.Itinerary and stores in the DTO.
func (dto *ItineraryDTO) FromModelToDto(m *models.Itinerary) {
	legs := make([]*pb.Leg, len(m.Legs))
	for i, l := range m.Legs {
		legs[i] = &pb.Leg{
			Duration: l.Duration,
			Distance: l.Distance,
			Mode:     l.Mode,
			Start: &pb.Schedule{
				ScheduledTime: l.Start.UTC().Format(time.RFC3339),
			},
			End: &pb.Schedule{
				ScheduledTime: l.End.UTC().Format(time.RFC3339),
			},
			From:  convertPlace(l.From),
			To:    convertPlace(l.To),
			Route: convertRoute(l.Route),
			LegGeometry: &pb.LegGeometry{
				Points: l.LegGeometry.Points,
				Length: l.LegGeometry.Length,
			},
			IntermediateStops: convertIntermediateStops(l.IntermediateStops),
			Steps:             convertSteps(l.Steps),
			Trip:              &pb.TripOtp{GtfsId: l.Trip.GtfsId},
		}
	}

	dto.Itinerary = &pb.Itinerary{
		Id:                m.ID,
		Start:             m.Start.UTC().Format(time.RFC3339),
		End:               m.End.UTC().Format(time.RFC3339),
		Duration:          m.Duration,
		NumberOfTransfers: m.NumberOfTransfers,
		Legs:              legs,
		CreatedAt:         m.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:         m.UpdatedAt.UTC().Format(time.RFC3339),
		User:              m.User,
		Tenant:            m.Tenant,
	}
}

// ToModel converts pb.Itinerary to models.Itinerary.
func (dto *ItineraryDTO) ToModel(pbItinerary *pb.Itinerary) *models.Itinerary {
	legs := make([]models.Leg, len(pbItinerary.Legs))
	for i, l := range pbItinerary.Legs {
		startTime, _ := time.Parse(time.RFC3339, l.Start.GetScheduledTime())
		startTime = startTime.UTC()

		endTime, _ := time.Parse(time.RFC3339, l.End.GetScheduledTime())
		endTime = endTime.UTC()
		legs[i] = models.Leg{
			Duration: l.Duration,
			Distance: l.Distance,
			Mode:     l.Mode,
			Start:    startTime,
			End:      endTime,
			From:     toModelPlace(l.From),
			To:       toModelPlace(l.To),
			Route:    toModelRoute(l.Route),
			LegGeometry: models.LegGeometry{
				Points: l.GetLegGeometry().Points,
				Length: l.GetLegGeometry().Length,
			},
			IntermediateStops: toModelIntermediateStops(l.IntermediateStops),
			Steps:             toModelSteps(l.Steps),
			Trip: models.TripOtp{
				GtfsId: l.Trip.GetGtfsId(),
			},
		}
	}

	startTime, _ := time.Parse(time.RFC3339, pbItinerary.Start)
	startTime = startTime.UTC()

	endTime, _ := time.Parse(time.RFC3339, pbItinerary.End)
	endTime = endTime.UTC()

	return &models.Itinerary{
		ID:                pbItinerary.Id,
		Start:             startTime,
		End:               endTime,
		Duration:          pbItinerary.Duration,
		NumberOfTransfers: pbItinerary.NumberOfTransfers,
		Legs:              legs,
	}
}

func convertPlace(p models.Place) *pb.Place {
	return &pb.Place{
		Lat: p.Lat,
		Lon: p.Lon,
		Arrival: &pb.Schedule{
			ScheduledTime: p.Arrival.ScheduleTime.UTC().Format(time.RFC3339),
		},
		Departure: &pb.Schedule{
			ScheduledTime: p.Departure.ScheduleTime.UTC().Format(time.RFC3339),
		},
		Stop: &pb.Stop{
			GtfsId: p.Stop.GtfsId,
		},
	}
}

func convertRoute(r models.Route) *pb.Route {
	return &pb.Route{
		GtfsId:    r.GtfsId,
		LongName:  r.LongName,
		ShortName: r.ShortName,
		Color:     r.Color,
		Agency: &pb.Agency{
			Id: r.Agency.Id,
		},
	}
}

func convertIntermediateStops(stops []models.IntermediateStops) []*pb.IntermediateStop {
	out := make([]*pb.IntermediateStop, len(stops))
	for i, s := range stops {
		out[i] = &pb.IntermediateStop{
			Name: s.Name,
			Lat:  s.Lat,
			Lon:  s.Lon,
		}
	}
	return out
}

func convertSteps(steps []models.Step) []*pb.Step {
	out := make([]*pb.Step, len(steps))
	for i, s := range steps {
		out[i] = &pb.Step{
			StreetName: s.StreetName,
			Distance:   s.Distance,
			Lat:        s.Lat,
			Lon:        s.Lon,
		}
	}
	return out
}

func toModelPlace(p *pb.Place) models.Place {
	if p == nil {
		return models.Place{}
	}

	arrivalTime, _ := time.Parse(time.RFC3339, p.GetArrival().GetScheduledTime())
	arrivalTime = arrivalTime.UTC()

	departureTime, _ := time.Parse(time.RFC3339, p.GetDeparture().GetScheduledTime())
	departureTime = departureTime.UTC()

	return models.Place{
		Lat: p.Lat,
		Lon: p.Lon,
		Arrival: models.Schedule{
			ScheduleTime: arrivalTime,
		},
		Departure: models.Schedule{
			ScheduleTime: departureTime,
		},
		Stop: models.Stop{
			GtfsId: p.GetStop().GetGtfsId(),
		},
	}
}

func toModelRoute(r *pb.Route) models.Route {
	if r == nil {
		return models.Route{}
	}
	return models.Route{
		GtfsId:    r.GtfsId,
		LongName:  r.LongName,
		ShortName: r.ShortName,
		Color:     r.Color,
		Agency: models.Agency{
			Id: r.GetAgency().GetId(),
		},
	}
}

func toModelIntermediateStops(stops []*pb.IntermediateStop) []models.IntermediateStops {
	out := make([]models.IntermediateStops, len(stops))
	for i, s := range stops {
		out[i] = models.IntermediateStops{
			Name: s.Name,
			Lat:  s.Lat,
			Lon:  s.Lon,
		}
	}
	return out
}

func toModelSteps(steps []*pb.Step) []models.Step {
	out := make([]models.Step, len(steps))
	for i, s := range steps {
		out[i] = models.Step{
			StreetName: s.StreetName,
			Distance:   s.Distance,
			Lat:        s.Lat,
			Lon:        s.Lon,
		}
	}
	return out
}
