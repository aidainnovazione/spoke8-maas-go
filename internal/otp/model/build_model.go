package model

import "time"

type Status string

const (
	StatusCompleted Status = "COMPLETED"
	StatusScheduled Status = "SCHEDULED"
	StatusRunning   Status = "RUNNING"
	StatusPending   Status = "PENDING"
	StatusFailed    Status = "FAILED"
	StatusStopped   Status = "STOPPED"
	StatusOff       Status = "OFF"
)

type BuildConfig struct {
	Name        string
	TransitFeed []TransitFeed
}

type Build struct {
	ID             int32
	Name           string
	StartDate      time.Time
	EndDate        time.Time
	TransitFeeds   []TransitFeed
	Status         Status
	Logs           string
	Configurations string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	User           string
	Tenant         string
}

type BuildMessage struct {
	Action string
	Build  Build
	User   string
	Tenant string
}
