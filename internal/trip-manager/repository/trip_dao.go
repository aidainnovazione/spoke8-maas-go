package repository

import (
	"encoding/json"
	"fmt"
	"maas-go/internal/trip-manager/models"
)

// ItineraryDao wraps the DB Trip struct for conversion
type ItineraryDao struct {
	Itinerary
}

// FromModel populates DAO from models.Itinerary
func (dao *ItineraryDao) FromModel(m *models.Itinerary, user string, tenant string) error {
	dao.ID = m.ID
	dao.Start = m.Start
	dao.End = m.End
	dao.Duration = m.Duration
	dao.NumberOfTransfers = m.NumberOfTransfers

	legsJSON, err := json.Marshal(m.Legs)
	if err != nil {
		return fmt.Errorf("failed to marshal Legs: %w", err)
	}
	dao.Legs = legsJSON

	dao.CreatedAt = m.CreatedAt
	dao.UpdatedAt = m.UpdatedAt
	dao.User = user
	dao.Tenant = tenant

	return nil
}

// ToModel converts DAO back to models.Itinerary
func (dao *ItineraryDao) ToModel() (*models.Itinerary, error) {
	var legs []models.Leg
	if err := json.Unmarshal(dao.Legs, &legs); err != nil {
		return nil, fmt.Errorf("failed to unmarshal Legs: %w", err)
	}

	return &models.Itinerary{
		ID:                dao.ID,
		Start:             dao.Start,
		End:               dao.End,
		Duration:          dao.Duration,
		NumberOfTransfers: dao.NumberOfTransfers,
		Legs:              legs,
		CreatedAt:         dao.CreatedAt,
		UpdatedAt:         dao.UpdatedAt,
		User:              dao.User,
		Tenant:            dao.Tenant,
	}, nil
}
