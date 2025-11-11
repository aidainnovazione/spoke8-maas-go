package controller

import (
	"context"
	"maas-go/internal/trip-manager/dtos"
	"maas-go/internal/trip-manager/proto/pb"
	"maas-go/internal/trip-manager/service"
	"maas-go/pkg/authz"
	"maas-go/pkg/logger"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TripController struct {
	pb.UnimplementedTripServiceServer
	tripService *service.TripService
	logger      logger.Logger
}

func NewTripController(tripService *service.TripService, logger logger.Logger) *TripController {
	return &TripController{
		tripService: tripService,
		logger:      logger,
	}
}

// RegisterTrip
func (c *TripController) RegisterTrip(ctx context.Context, req *pb.RegisterTripRequest) (*pb.RegisterTripResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("RegisterTrip error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	itinerary := req.GetItinerary()
	if itinerary == nil {
		c.logger.Error("RegisterTrip error: missing itinerary")
		return nil, status.Errorf(codes.InvalidArgument, "missing itinerary")
	}
	itineraryDTO := dtos.ItineraryDTO{}

	// Convert DTO to internal model for business loggeric
	itineraryModel := itineraryDTO.ToModel(itinerary)
	if itineraryModel == nil {
		c.logger.Error("RegisterTrip error: invalid itinerary")
		return nil, status.Errorf(codes.InvalidArgument, "invalid itinerary")
	}

	// Call service layer to register trip
	_, err = c.tripService.RegisterItinerary(ctx, *itineraryModel, user.Username, user.Tenant)
	if err != nil {
		c.logger.Errorf("RegisterTrip service error: %v", err)
		return nil, status.Errorf(codes.Internal, "service error: %v", err)
	}

	// Return response protobuf
	return &pb.RegisterTripResponse{
		Result:  &pb.Result{ExitCode: "0", Text: "OK"},
		Message: "Trip registered successfully",
	}, nil
}

// UpdateTrip
func (c *TripController) UpdateTrip(ctx context.Context, req *pb.UpdateTripRequest) (*pb.UpdateTripResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("UpdateTrip error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	itineraryDTO := dtos.ItineraryDTO{}

	itineraryModel := itineraryDTO.ToModel(req.GetItinerary())
	if itineraryModel == nil {
		c.logger.Error("UpdateTrip error: invalid itinerary")
		return nil, status.Errorf(codes.InvalidArgument, "invalid itinerary")
	}

	id := req.GetId()
	itineraryModel.ID = id

	_, err = c.tripService.UpdateItinerary(ctx, itineraryModel, user.Username, user.Tenant)
	if err != nil {
		c.logger.Errorf("UpdateTrip service error: %v", err)
		return nil, status.Errorf(codes.Internal, "service error: %v", err)
	}

	return &pb.UpdateTripResponse{
		Result:  &pb.Result{ExitCode: "0", Text: "OK"},
		Message: "Trip updated successfully",
	}, nil
}

func (c *TripController) GetTrip(ctx context.Context, req *pb.TripRequest) (*pb.TripResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("GetTrip error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	id := req.GetId()

	itinerary, err := c.tripService.GetItinerary(ctx, id, user.Username, user.Tenant)
	if err != nil {
		c.logger.Errorf("GetTrip failed to get trip: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to get trip: %v", err)
	}

	dto := dtos.ItineraryDTO{}
	dto.FromModelToDto(itinerary)

	return &pb.TripResponse{
		Itinerary: dto.Itinerary,
	}, nil
}

// List Active Trips
func (c *TripController) ListActiveTrips(ctx context.Context, req *pb.ListTripsRequest) (*pb.ListTripsResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("ListActiveTrips error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	limit := req.GetLimit()
	offset := req.GetOffset()

	itineraries, err := c.tripService.ListActiveItineraries(ctx, user.Username, user.Tenant, limit, offset)
	if err != nil {
		c.logger.Errorf("ListActiveTrips failed to list active trips: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to list active trips: %v", err)
	}

	var itineraryProtos []*pb.Itinerary
	for _, itinerary := range itineraries {
		dto := dtos.ItineraryDTO{}
		dto.FromModelToDto(&itinerary)
		itineraryProtos = append(itineraryProtos, dto.Itinerary)
	}

	return &pb.ListTripsResponse{
		Itineraries: itineraryProtos,
	}, nil
}

// List History Trips
func (c *TripController) ListHistoryTrips(ctx context.Context, req *pb.ListHistoryTripsRequest) (*pb.ListTripsResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("ListHistoryTrips error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	limit := req.GetLimit()
	offset := req.GetOffset()
	date := req.GetDate()
	if date == "" {
		c.logger.Errorf("date parameter is required in format YYYY-MM")
		return nil, status.Errorf(codes.InvalidArgument, "date parameter is required in format YYYY-MM")
	}

	itineraries, err := c.tripService.ListHistoryItineraries(ctx, user.Username, user.Tenant, limit, offset, date)
	if err != nil {
		c.logger.Errorf("ListHistoryTrips failed to list history trips: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to list history trips: %v", err)
	}

	var itineraryProtos []*pb.Itinerary
	for _, itinerary := range itineraries {
		dto := dtos.ItineraryDTO{}
		dto.FromModelToDto(&itinerary)
		itineraryProtos = append(itineraryProtos, dto.Itinerary)
	}

	return &pb.ListTripsResponse{
		Itineraries: itineraryProtos,
	}, nil
}

// DeleteTrip
func (c *TripController) DeleteTrip(ctx context.Context, req *pb.EndTripRequest) (*pb.EndTripResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("DeleteTrip error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	id := req.GetId()

	_, err = c.tripService.DeleteItinerary(ctx, id, user.Username, user.Tenant)
	if err != nil {
		c.logger.Errorf("DeleteTrip service error: %v", err)
		return nil, status.Errorf(codes.Internal, "service error: %v", err)
	}

	return &pb.EndTripResponse{
		Result:  &pb.Result{ExitCode: "0", Text: "OK"},
		Message: "Trip deleted successfully",
	}, nil
}

func (c *TripController) CreateSearch(ctx context.Context, req *pb.SaveSearchRequest) (*pb.SaveSearchResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("SaveSearch error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	searchDto := dtos.SearchDTO{}
	searchModel := searchDto.ToModel(req.GetSearch())
	if searchModel == nil {
		c.logger.Error("SaveSearch error: invalid search request")
		return nil, status.Errorf(codes.InvalidArgument, "invalid search request")
	}

	saved, err := c.tripService.SaveSearch(ctx, *searchModel, user.Username, user.Tenant)
	if err != nil {
		c.logger.Errorf("SaveSearch service error: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to save search: %v", err)
	}

	responseDto := dtos.SearchDTO{}
	responseDto.FromModel(saved)

	return &pb.SaveSearchResponse{
		Result:  &pb.Result{ExitCode: "0", Text: "OK"},
		Message: "Search saved successfully",
	}, nil
}

func (c *TripController) LastSearches(ctx context.Context, req *pb.LastSearchRequest) (*pb.LastSearchResponse, error) {
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.logger.Errorf("LastSearch error: user not authenticated: %v", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	limit := req.GetLimit()
	offset := req.GetOffset()

	searches, err := c.tripService.LastSearches(ctx, user.Username, user.Tenant, offset, limit)
	if err != nil {
		c.logger.Errorf("LastSearches service error: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to fetch last searches: %v", err)
	}

	var searchProtos []*pb.TripSearch
	for _, s := range searches {
		dto := dtos.SearchDTO{}
		dto.FromModel(&s)
		searchProtos = append(searchProtos, dto.TripSearch)
	}

	return &pb.LastSearchResponse{
		Search: searchProtos,
	}, nil
}

func (c *TripController) HandleDsrmNotification(ctx context.Context, payload map[string]interface{}) error {
	c.logger.Infof("Handling DSRM notification")

	return c.tripService.ProcessDsrmNotification(ctx, payload)
}
