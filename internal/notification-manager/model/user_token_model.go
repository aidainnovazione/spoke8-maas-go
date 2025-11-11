package model

import (
	"time"
)

type UserToken struct {
	User      string
	Tenant    string
	Token     string
	Platform  string
	CreatedAt time.Time
}
