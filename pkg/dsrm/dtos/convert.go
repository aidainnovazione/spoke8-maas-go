package dtos

import (
	"fmt"
	"strings"
	"time"

	tripManager "maas-go/internal/trip-manager/models"
	"maas-go/pkg/dsrm"
	"maas-go/pkg/otp"
)

func ConvertToDSRMTrip(itinerary tripManager.Itinerary, ID int32, otpClient *otp.OTPClient, dsrmClient dsrm.DSRMClient, update bool) (map[string]interface{}, error) {
	var tratte []map[string]interface{}

	replaceID := func(s string) string {
		return strings.ReplaceAll(s, "NETEX_ITF3:IT:ITF3", "IT:ITF")
	}

	loc, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		return nil, fmt.Errorf("failed to load location: %w", err)
	}

	for i, leg := range itinerary.Legs {
		idProgTratta := fmt.Sprintf("%d", i+1)

		if leg.Route.GtfsId != "" && leg.From.Stop.GtfsId != "" && leg.To.Stop.GtfsId != "" {
			idOperatore, err := otpClient.OperatorID(leg.Route.GtfsId)
			if err != nil {
				return nil, fmt.Errorf("failed to get operator ID for route %s: %w", leg.Route.GtfsId, err)
			}

			netex := map[string]interface{}{
				"idCorsa":     replaceID(leg.Trip.GtfsId),
				"idLinea":     replaceID(leg.Route.GtfsId),
				"idOperatore": replaceID(idOperatore),
				"fermataPartenza": map[string]interface{}{
					"id":                replaceID(leg.From.Stop.GtfsId),
					"timestampArrivo":   leg.From.Arrival.ScheduleTime.In(loc).Format(time.RFC3339),
					"timestampPartenza": leg.From.Departure.ScheduleTime.In(loc).Format(time.RFC3339),
				},
				"fermataArrivo": map[string]interface{}{
					"id":                replaceID(leg.To.Stop.GtfsId),
					"timestampArrivo":   leg.To.Arrival.ScheduleTime.In(loc).Format(time.RFC3339),
					"timestampPartenza": leg.To.Departure.ScheduleTime.In(loc).Format(time.RFC3339),
				},
			}

			tratte = append(tratte, map[string]interface{}{
				"idProgressivoTratta": idProgTratta,
				"sogliaSegnalazione":  dsrmClient.Config.ThresholdSignaling,
				"trattaNetex":         netex,
				"trattaSharing":       nil,
			})

		} else {
			// SharingLeg / Foot path
			sharing := map[string]interface{}{
				"tipologiaVeicolo":  "foot",
				"timestampPartenza": leg.Start.In(loc).Format(time.RFC3339),
				"sharingFreeFloating": map[string]interface{}{
					"coordinateGeografichePartenza": map[string]string{
						"latitudine":  fmt.Sprintf("%.6f", leg.From.Lat),
						"longitudine": fmt.Sprintf("%.6f", leg.From.Lon),
					},
					"coordinateGeograficheDestinazione": map[string]string{
						"latitudine":  fmt.Sprintf("%.6f", leg.To.Lat),
						"longitudine": fmt.Sprintf("%.6f", leg.To.Lon),
					},
				},
			}

			tratte = append(tratte, map[string]interface{}{
				"idProgressivoTratta": idProgTratta,
				"sogliaSegnalazione":  dsrmClient.Config.ThresholdSignaling,
				"trattaNetex":         nil,
				"trattaSharing":       sharing,
			})
		}
	}

	gruppoTratte := []map[string]interface{}{
		{
			"identificativoProgressivoTratta": "1",
			"tariffa":                         dsrmClient.Config.Fare,
			"tipoTariffa":                     dsrmClient.Config.FareType,
			"tipoPagamento":                   dsrmClient.Config.PaymentType,
			"tratte":                          tratte,
		},
	}

	startLocal := itinerary.Start.In(loc)
	endLocal := itinerary.End.In(loc)

	viaggio := map[string]interface{}{
		"numeroProgressivoViaggio": fmt.Sprintf("%d", ID),
		"statoViaggio":             "IN_CORSO",
		"idViaggiatore":            dsrmClient.Config.TravelerId,
		"tipoViaggiatore":          dsrmClient.Config.TravelerType,
		"versioneNap":              dsrmClient.Config.NapVersion,
		"costoServizio":            dsrmClient.Config.ServiceCost,
		"timestampInizioViaggio":   startLocal.Format(time.RFC3339),
		"timestampFineViaggio":     endLocal.Format(time.RFC3339),
		"serviziComplementari":     []interface{}{},
		"gruppoTratte":             gruppoTratte,
	}

	if update {
		viaggio["fonteRipianificazione"] = dsrmClient.Config.SourceReplanning
		viaggio["motivoRipianificazione"] = dsrmClient.Config.ReasonReplanning
	}

	return viaggio, nil
}
