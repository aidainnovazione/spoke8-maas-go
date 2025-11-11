package model

import (
	"time"
)

type Notification struct {
	ID        int64
	User      string
	Tenant    string
	Title     string
	Body      string
	Data      map[string]interface{}
	IsRead    bool
	CreatedAt time.Time
}
