package model

import "time"

type Instance struct {
	ID        int32
	Name      string
	Build     Build
	Status    Status
	Error     string
	CreatedAt time.Time
	UpdatedAt time.Time
	User      string
	Tenant    string
}

type InstanceMessage struct {
	Action   string
	Instance Instance
	User     string
	Tenant   string
}
