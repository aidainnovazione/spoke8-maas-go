package models

import "time"

type Itinerary struct {
	ID                int32
	Start             time.Time
	End               time.Time
	Duration          int32
	NumberOfTransfers int32
	Legs              []Leg
	CreatedAt         time.Time
	UpdatedAt         time.Time
	User              string
	Tenant            string
}

type Leg struct {
	Duration          int32
	Distance          float64
	Mode              string
	From              Place
	To                Place
	Start             time.Time
	End               time.Time
	Route             Route
	LegGeometry       LegGeometry
	IntermediateStops []IntermediateStops
	Steps             []Step
	Trip              TripOtp
}

type Place struct {
	Lat       float64
	Lon       float64
	Arrival   Schedule
	Departure Schedule
	Stop      Stop
}

type Schedule struct {
	ScheduleTime time.Time
}

type Stop struct {
	GtfsId string
}

type Route struct {
	GtfsId    string
	Agency    Agency
	LongName  string
	ShortName string
	Color     string
}

type LegGeometry struct {
	Points string
	Length int32
}

type IntermediateStops struct {
	Name string
	Lat  float64
	Lon  float64
}

type Step struct {
	StreetName string
	Distance   float64
	Lat        float64
	Lon        float64
}

type TripOtp struct {
	GtfsId string
}

type Agency struct {
	Id string
}
