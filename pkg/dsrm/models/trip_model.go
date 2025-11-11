package models

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Trip struct {
	ID                    int32
	ReplanningReason      string
	ReplanningSource      string
	TripProgressiveNumber string
	TripStatus            string
	TravelerId            string
	TravelerType          string
	NapVersion            pgtype.Text
	ServiceCost           string
	TripStartTimestamp    time.Time
	TripEndTimestamp      *time.Time
	ComplementaryServices []ComplementaryService
	RouteGroups           []RouteGroup
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type ComplementaryService struct {
	ComplementaryServiceProgressiveId string
	Description                       string
	FareType                          string
	PaymentType                       string
	Cost                              string
	Position                          string
	StartTimestamp                    time.Time
	EndTimestamp                      time.Time
}

type Coordinates struct {
	Latitude  string
	Longitude string
}

type SharingStationBase struct {
	DepartureStallId string
	ArrivalStallId   string
}

type SharingParking struct {
	DepartureFacilityRefId string
	DepartureCoordinates   Coordinates
	ArrivalCoordinates     Coordinates
	ArrivalFacilityRefId   string
}

type StopTime struct {
	Id                 string
	ArrivalTimestamp   time.Time
	DepartureTimestamp time.Time
}

type NetexLeg struct {
	VehicleId     string
	RideId        string
	OperatorId    string
	LineId        string
	ArrivalStop   StopTime
	DepartureStop StopTime
}

type SharingLeg struct {
	OperatorId             string
	VehicleId              string
	VehicleType            string
	DepartureTimestamp     time.Time
	StationBase            SharingStationBase
	DepartureCoordinates   Coordinates
	DestinationCoordinates Coordinates
	Parking                SharingParking
}

type Routes struct {
	AlertThreshold   string
	ProgressiveLegId string
	SharingLeg       SharingLeg
	NetexLeg         NetexLeg
}

type RouteGroup struct {
	Fare                     string
	FareType                 string
	PaymentType              string
	ProgressiveLegIdentifier string
	Routes                   []Routes
}
