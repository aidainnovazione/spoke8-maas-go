package models

import "time"

type TripSearch struct {
	Origin      Location
	Destination Location
	TripType    string
	Date        time.Time
	Time        time.Time
	Mode        []string
	SearchedAt  time.Time
	User        string
	Tenant      string
}

type Location struct {
	LocationID  string
	Lat         float64
	Lon         float64
	DisplayName string
}
