package service

import (
	"context"
	"fmt"
	"maas-go/internal/trip-manager/models"
	"maas-go/internal/trip-manager/repository"
	"maas-go/pkg/dsrm"
	dsrmDto "maas-go/pkg/dsrm/dtos"
	"maas-go/pkg/logger"
	notificationclient "maas-go/pkg/notification-client"
	notificationModels "maas-go/pkg/notification-client/models"
	"maas-go/pkg/otp"
	"time"

	"google.golang.org/grpc/metadata"
)

type TripService struct {
	repo               *repository.Queries
	dsrmClient         *dsrm.DSRMClient
	otpClient          *otp.OTPClient
	delayThreshold     time.Duration
	notificationClient *notificationclient.NotificationClient
	logger             logger.Logger
}

func NewTripService(repo *repository.Queries, dsrmClient *dsrm.DSRMClient, otpClient *otp.OTPClient, delayThreshold int64, notificationClient *notificationclient.NotificationClient, logger logger.Logger) *TripService {
	return &TripService{
		repo:               repo,
		dsrmClient:         dsrmClient,
		otpClient:          otpClient,
		delayThreshold:     time.Duration(delayThreshold) * time.Minute,
		notificationClient: notificationClient,
		logger:             logger,
	}
}

// Register Itinerary
func (s *TripService) RegisterItinerary(ctx context.Context, itinerary models.Itinerary, user string, tenant string) (*models.Itinerary, error) {
	dao := &repository.ItineraryDao{}
	if err := dao.FromModel(&itinerary, user, tenant); err != nil {
		return nil, err
	}

	// Step 1: Save itinerary in DB to get the ID first
	created, err := s.repo.RegisterItinerary(ctx, repository.RegisterItineraryParams{
		Start:             dao.Start,
		End:               dao.End,
		Duration:          dao.Duration,
		NumberOfTransfers: dao.NumberOfTransfers,
		Legs:              dao.Legs,
		User:              user,
		Tenant:            tenant,
		IDDsrm:            "",
		IDTrip:            "",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create itinerary: %w", err)
	}

	if !s.dsrmClient.Config.Enable {
		createdDao := repository.ItineraryDao{
			Itinerary: created,
		}
		return createdDao.ToModel()
	}
	// Step 2: Use the generated ID to create the DSRM trip
	dsrmTrip, err := dsrmDto.ConvertToDSRMTrip(itinerary, created.ID, s.otpClient, *s.dsrmClient, false)
	if err != nil {
		_, err := s.repo.DeleteItinerary(ctx, repository.DeleteItineraryParams{
			ID:   created.ID,
			User: user,
		})
		return nil, fmt.Errorf("failed to convert itinerary to dsrm trip: %w", err)
	}

	// Step 3: Register trip in DSRM
	idOggetto, idViaggio, err := s.dsrmClient.AddTrip(dsrmTrip)
	if err != nil {
		_, err := s.repo.DeleteItinerary(ctx, repository.DeleteItineraryParams{
			ID:   created.ID,
			User: user,
		})
		return nil, fmt.Errorf("failed to register trip with DSRM: %w", err)
	}

	// Step 4: Update the existing itinerary with DSRM info
	updated, err := s.repo.UpdateItinerary(ctx, repository.UpdateItineraryParams{
		ID:                created.ID,
		Start:             dao.Start,
		End:               dao.End,
		Duration:          dao.Duration,
		NumberOfTransfers: dao.NumberOfTransfers,
		Legs:              dao.Legs,
		User:              user,
		Tenant:            tenant,
		IDDsrm:            idOggetto,
		IDTrip:            idViaggio,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update itinerary with DSRM IDs: %w", err)
	}

	updatedDao := &repository.ItineraryDao{
		Itinerary: updated,
	}
	return updatedDao.ToModel()
}

// Get Itinerary
func (s *TripService) GetItinerary(ctx context.Context, id int32, user string, tenant string) (*models.Itinerary, error) {
	found, err := s.repo.GetItinerary(ctx, repository.GetItineraryParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}
	dao := &repository.ItineraryDao{
		Itinerary: found,
	}
	return dao.ToModel()
}

// List Active Itineraries
func (s *TripService) ListActiveItineraries(ctx context.Context, user string, tenant string, limit, offset int32) ([]models.Itinerary, error) {
	rows, err := s.repo.ListActiveItineraries(ctx, repository.ListActiveItinerariesParams{
		User:    user,
		Tenant:  tenant,
		Limit:   limit,
		Offset:  offset,
		Column5: int32(s.delayThreshold.Minutes()),
	})
	if err != nil {
		return nil, err
	}

	result := make([]models.Itinerary, 0, len(rows))
	for _, row := range rows {
		dao := &repository.ItineraryDao{Itinerary: row}
		it, err := dao.ToModel()
		if err != nil {
			continue
		}
		result = append(result, *it)
	}
	return result, nil
}

// List History Itineraries
func (s *TripService) ListHistoryItineraries(ctx context.Context, user string, tenant string, limit, offset int32, date string) ([]models.Itinerary, error) {
	filterDate, err := time.Parse("2006-01", date)
	if err != nil {
		return nil, fmt.Errorf("invalid date format (expected YYYY-MM): %w", err)
	}

	startDate := time.Date(filterDate.Year(), filterDate.Month(), 1, 0, 0, 0, 0, time.UTC)

	rows, err := s.repo.ListHistoryItineraries(ctx, repository.ListHistoryItinerariesParams{
		User:   user,
		Tenant: tenant,
		Limit:  limit,
		Offset: offset,
		End:    startDate,
	})
	if err != nil {
		return nil, err
	}

	result := make([]models.Itinerary, 0, len(rows))
	for _, row := range rows {
		dao := &repository.ItineraryDao{Itinerary: row}
		it, err := dao.ToModel()
		if err != nil {
			continue
		}
		result = append(result, *it)
	}
	return result, nil
}

// Update Itinerary
func (s *TripService) UpdateItinerary(ctx context.Context, itinerary *models.Itinerary, user string, tenant string) (*models.Itinerary, error) {
	existing, err := s.repo.GetItinerary(ctx, repository.GetItineraryParams{
		ID:   itinerary.ID,
		User: user,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch itinerary for update: %w", err)
	}

	dao := &repository.ItineraryDao{}
	if err := dao.FromModel(itinerary, user, tenant); err != nil {
		return nil, err
	}

	updated, err := s.repo.UpdateItinerary(ctx, repository.UpdateItineraryParams{
		ID:                dao.ID,
		Start:             dao.Start,
		End:               dao.End,
		Duration:          dao.Duration,
		NumberOfTransfers: dao.NumberOfTransfers,
		Legs:              dao.Legs,
		User:              user,
		Tenant:            tenant,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update itinerary: %w", err)
	}

	if s.dsrmClient.Config.Enable {
		dsrmTrip, err := dsrmDto.ConvertToDSRMTrip(*itinerary, dao.ID, s.otpClient, *s.dsrmClient, true)
		if err != nil {
			return nil, fmt.Errorf("failed to convert itinerary to dsrm trip: %w", err)
		}

		idOggetto, idViaggio, err := s.dsrmClient.UpdateTrip(dsrmTrip, existing.IDDsrm)
		if err != nil {
			return nil, fmt.Errorf("failed to register trip with DSRM: %w", err)
		}

		updated, err := s.repo.UpdateItinerary(ctx, repository.UpdateItineraryParams{
			ID:                dao.ID,
			Start:             dao.Start,
			End:               dao.End,
			Duration:          dao.Duration,
			NumberOfTransfers: dao.NumberOfTransfers,
			Legs:              dao.Legs,
			User:              user,
			Tenant:            tenant,
			IDDsrm:            idOggetto,
			IDTrip:            idViaggio,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to update itinerary: %w", err)
		}

		updatedDao := &repository.ItineraryDao{
			Itinerary: updated,
		}

		return updatedDao.ToModel()
	}

	updatedDao := &repository.ItineraryDao{
		Itinerary: updated,
	}

	return updatedDao.ToModel()
}

// Delete Itinerary
func (s *TripService) DeleteItinerary(ctx context.Context, id int32, user string, tenant string) (*models.Itinerary, error) {
	itinerary, err := s.repo.GetItinerary(ctx, repository.GetItineraryParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get itinerary before delete: %w", err)
	}

	if s.dsrmClient.Config.Enable {
		if err := s.dsrmClient.EndTrip(itinerary.End, itinerary.IDDsrm); err != nil {
			return nil, fmt.Errorf("failed to end trip on dsrm: %w", err)
		}
		dao := repository.ItineraryDao{
			Itinerary: itinerary,
		}
		return dao.ToModel()
	}

	deleted, err := s.repo.DeleteItinerary(ctx, repository.DeleteItineraryParams{
		ID:     id,
		User:   user,
		Tenant: tenant,
	})
	if err != nil {
		return nil, err
	}

	dao := &repository.ItineraryDao{
		Itinerary: deleted,
	}

	return dao.ToModel()
}

// SaveSearch saves a user's search history
func (s *TripService) SaveSearch(ctx context.Context, search models.TripSearch, user string, tenant string) (*models.TripSearch, error) {
	dao := &repository.SearchDao{}
	dao.FromModel(&search, user)

	saved, err := s.repo.CreateSearch(ctx, repository.CreateSearchParams{
		OriginLocationID:       dao.OriginLocationID,
		OriginLat:              dao.OriginLat,
		OriginLon:              dao.OriginLon,
		OriginDisplayName:      dao.OriginDisplayName,
		DestinationLocationID:  dao.DestinationLocationID,
		DestinationLat:         dao.DestinationLat,
		DestinationLon:         dao.DestinationLon,
		DestinationDisplayName: dao.DestinationDisplayName,
		TripType:               dao.TripType,
		Date:                   dao.Date,
		Time:                   dao.Time,
		Mode:                   dao.Mode,
		User:                   user,
		Tenant:                 tenant,
	})

	if err != nil {
		return nil, err
	}

	savedDao := &repository.SearchDao{Search: saved}

	return savedDao.ToModel(), nil
}

// LastSearch returns the most recent search
func (s *TripService) LastSearches(ctx context.Context, user string, tenant string, offset, limit int32) ([]models.TripSearch, error) {
	rows, err := s.repo.LastSearches(ctx, repository.LastSearchesParams{
		User:   user,
		Tenant: tenant,
		Offset: offset,
		Limit:  limit,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch last searches: %w", err)
	}

	var searches []models.TripSearch
	for _, r := range rows {
		dao := &repository.SearchDao{Search: r}
		searches = append(searches, *dao.ToModel())
	}
	return searches, nil
}

func (s *TripService) ProcessDsrmNotification(ctx context.Context, payload map[string]interface{}) error {
	listaViaggiRaw, ok := payload["listaViaggi"].([]interface{})
	if !ok {
		return fmt.Errorf("invalid listaViaggi in payload")
	}

	var ritardoInArrivo float64
	if v, ok := payload["ritardoInArrivo"].(float64); ok {
		ritardoInArrivo = v
	}

	delayArr := int32(ritardoInArrivo / 60)
	if delayArr <= 0 {
		return nil // no delay, skip
	}

	for _, v := range listaViaggiRaw {
		viaggio, ok := v.(map[string]interface{})
		if !ok {
			continue
		}

		idOggetto, _ := viaggio["idOggetto"].(string)
		idViaggio, _ := viaggio["idViaggio"].(string)

		// Fetch all itineraries for this DSRM trip
		itinerary, err := s.repo.GetItineraryByDSRM(ctx, repository.GetItineraryByDSRMParams{
			IDDsrm: idOggetto,
			IDTrip: idViaggio,
		})
		if err != nil {
			s.logger.Warnf("No itinerary found for idOggetto=%s, idViaggio=%s: %v", idOggetto, idViaggio, err)
			continue
		}

		// Notify all users linked to this DSRM trip
		if s.notificationClient != nil {
			n := notificationModels.Notification{
				Recipient: itinerary.User,
				Tenant:    itinerary.Tenant,
				Title:     "Aggiornamento Viaggio",
				Body:      fmt.Sprintf("Il tuo viaggio %s ha un ritardo di %d minuti", itinerary.IDTrip, delayArr),
				Data: map[string]interface{}{
					"tripId": fmt.Sprintf("%d", itinerary.ID),
					"type":   "trip-manager",
				},
			}

			incomingMD, _ := metadata.FromIncomingContext(ctx)
			grpcCtx := metadata.NewOutgoingContext(ctx, incomingMD)

			success, err := s.notificationClient.SendPushToUser(grpcCtx, n)
			if err != nil || !success {
				s.logger.Errorf("Failed to send notification to user %s: %v", itinerary.User, err)
			}
		}
	}

	return nil
}
