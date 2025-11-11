package model

import "time"

type TransitFeed struct {
	ID          int32
	FeedId      string
	SnapshotURL string
	Type        string
	Region      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	User        string
	Tenant      string
}
