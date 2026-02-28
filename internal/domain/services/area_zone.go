package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/pgsqlc"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/ports"
	"github.com/horiondreher/go-web-api-boilerplate/internal/geo"
	"github.com/jackc/pgx/v5"
)

func (service *ServiceManager) CreateArea(ctx context.Context, area ports.NewArea) (pgsqlc.CreateAreaRow, *domainerr.DomainError) {
	name := strings.TrimSpace(area.Name)
	if name == "" {
		return pgsqlc.CreateAreaRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"name": "must not be empty"}, errors.New("invalid area name"))
	}

	city := strings.TrimSpace(area.City)
	if city == "" {
		return pgsqlc.CreateAreaRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"city": "must not be empty"}, errors.New("invalid area city"))
	}

	if len(area.Polygon) < 3 {
		return pgsqlc.CreateAreaRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"polygon": "must include at least 3 points"}, errors.New("invalid polygon points"))
	}

	polygonPoints := make([]geo.Point, 0, len(area.Polygon))
	for _, point := range area.Polygon {
		candidate := geo.Point{Lat: point.Lat, Lng: point.Lng}
		if !geo.IsValidPoint(candidate) {
			return pgsqlc.CreateAreaRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"polygon": "contains invalid coordinates"}, errors.New("invalid polygon coordinates"))
		}
		polygonPoints = append(polygonPoints, candidate)
	}

	polygon, polygonErr := geo.NewPolygon(polygonPoints)
	if polygonErr != nil {
		return pgsqlc.CreateAreaRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"polygon": "invalid polygon shape"}, polygonErr)
	}

	polygonPointsJSON, marshalErr := json.Marshal(polygon.Points())
	if marshalErr != nil {
		return pgsqlc.CreateAreaRow{}, domainerr.NewDomainError(http.StatusInternalServerError, domainerr.InternalError, "failed to encode polygon", marshalErr)
	}

	createdArea, err := service.store.CreateArea(ctx, pgsqlc.CreateAreaParams{
		Name:          name,
		City:          city,
		PolygonPoints: polygonPointsJSON,
	})
	if err != nil {
		return pgsqlc.CreateAreaRow{}, domainerr.MatchPostgresError(err)
	}

	return createdArea, nil
}

func (service *ServiceManager) CreateZone(ctx context.Context, zone ports.NewZone) (pgsqlc.CreateZoneRow, *domainerr.DomainError) {
	name := strings.TrimSpace(zone.Name)
	if name == "" {
		return pgsqlc.CreateZoneRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"name": "must not be empty"}, errors.New("invalid zone name"))
	}

	city := strings.TrimSpace(zone.City)
	if city == "" {
		return pgsqlc.CreateZoneRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"city": "must not be empty"}, errors.New("invalid zone city"))
	}

	if len(zone.AreaIDs) == 0 {
		return pgsqlc.CreateZoneRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"area_ids": "must include at least 1 area id"}, errors.New("missing area ids"))
	}

	for _, areaID := range zone.AreaIDs {
		_, areaErr := service.store.GetAreaByID(ctx, areaID)
		if areaErr != nil {
			return pgsqlc.CreateZoneRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"area_ids": "contains unknown area id"}, areaErr)
		}
	}

	createdZone, createErr := service.store.CreateZone(ctx, pgsqlc.CreateZoneParams{
		MerchantID: zone.MerchantID,
		Name:       name,
		City:       city,
	})
	if createErr != nil {
		return pgsqlc.CreateZoneRow{}, domainerr.MatchPostgresError(createErr)
	}

	for _, areaID := range zone.AreaIDs {
		linkErr := service.store.CreateZoneArea(ctx, pgsqlc.CreateZoneAreaParams{
			MerchantID: zone.MerchantID,
			ZoneID:     createdZone.ID,
			AreaID:     areaID,
		})
		if linkErr != nil {
			return pgsqlc.CreateZoneRow{}, domainerr.MatchPostgresError(linkErr)
		}
	}

	return createdZone, nil
}

func (service *ServiceManager) AssignBranchServiceZones(ctx context.Context, assignment ports.AssignBranchZones) *domainerr.DomainError {
	if len(assignment.ZoneIDs) == 0 {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"zone_ids": "must include at least 1 zone id"}, errors.New("missing zone ids"))
	}

	_, branchErr := service.store.GetBranchByMerchantAndID(ctx, pgsqlc.GetBranchByMerchantAndIDParams{MerchantID: assignment.MerchantID, ID: assignment.BranchID})
	if branchErr != nil {
		return domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant branch", branchErr)
	}

	for _, zoneID := range assignment.ZoneIDs {
		_, zoneErr := service.store.GetZoneByMerchantAndID(ctx, pgsqlc.GetZoneByMerchantAndIDParams{
			MerchantID: assignment.MerchantID,
			ID:         zoneID,
		})
		if zoneErr != nil {
			return domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant zone", zoneErr)
		}

		createErr := service.store.CreateBranchServiceZone(ctx, pgsqlc.CreateBranchServiceZoneParams{
			MerchantID: assignment.MerchantID,
			BranchID:   assignment.BranchID,
			ZoneID:     zoneID,
		})
		if createErr != nil {
			return domainerr.MatchPostgresError(createErr)
		}
	}

	return nil
}

func (service *ServiceManager) ListAreas(ctx context.Context, _ uuid.UUID, city string) ([]pgsqlc.ListAreasRow, *domainerr.DomainError) {
	requestedCity := strings.TrimSpace(city)

	if requestedCity == "" {
		areas, err := service.store.ListAreas(ctx)
		if err != nil {
			return nil, domainerr.MatchPostgresError(err)
		}
		return areas, nil
	}

	areasByCity, err := service.store.ListAreasByCity(ctx, requestedCity)
	if err != nil {
		return nil, domainerr.MatchPostgresError(err)
	}

	areas := make([]pgsqlc.ListAreasRow, 0, len(areasByCity))
	for _, area := range areasByCity {
		areas = append(areas, pgsqlc.ListAreasRow{
			ID:            area.ID,
			Name:          area.Name,
			City:          area.City,
			PolygonPoints: area.PolygonPoints,
			CreatedAt:     area.CreatedAt,
			ModifiedAt:    area.ModifiedAt,
		})
	}

	return areas, nil
}

func (service *ServiceManager) SetSessionArea(ctx context.Context, request ports.SetSessionArea) (pgsqlc.GetSessionAreaByMerchantAndSessionRow, *domainerr.DomainError) {
	manualSelection := request.AreaID != nil
	coordinateSelection := request.Lat != nil && request.Lng != nil

	if manualSelection == coordinateSelection {
		return pgsqlc.GetSessionAreaByMerchantAndSessionRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"area_id": "provide either area_id or coordinates", "coordinates": "provide either area_id or coordinates"}, errors.New("invalid session area resolution payload"))
	}

	var areaID uuid.UUID
	resolutionSource := "manual"

	if manualSelection {
		areaID = *request.AreaID
		_, areaErr := service.store.GetAreaByID(ctx, areaID)
		if areaErr != nil {
			return pgsqlc.GetSessionAreaByMerchantAndSessionRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"area_id": "unknown area id"}, areaErr)
		}
	} else {
		lat := *request.Lat
		lng := *request.Lng

		selectionPoint := geo.Point{Lat: lat, Lng: lng}
		if !geo.IsValidPoint(selectionPoint) {
			return pgsqlc.GetSessionAreaByMerchantAndSessionRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"coordinates": "invalid coordinates"}, errors.New("invalid coordinates"))
		}

		areas, listErr := service.store.ListAreas(ctx)
		if listErr != nil {
			return pgsqlc.GetSessionAreaByMerchantAndSessionRow{}, domainerr.MatchPostgresError(listErr)
		}

		resolved := false
		for _, area := range areas {
			polygonPoints := make([]geo.Point, 0)
			if unmarshalErr := json.Unmarshal(area.PolygonPoints, &polygonPoints); unmarshalErr != nil {
				return pgsqlc.GetSessionAreaByMerchantAndSessionRow{}, domainerr.NewDomainError(http.StatusInternalServerError, domainerr.InternalError, "invalid area polygon", unmarshalErr)
			}

			polygon, polygonErr := geo.NewPolygon(polygonPoints)
			if polygonErr != nil {
				return pgsqlc.GetSessionAreaByMerchantAndSessionRow{}, domainerr.NewDomainError(http.StatusInternalServerError, domainerr.InternalError, "invalid area polygon", polygonErr)
			}

			if !polygon.Contains(selectionPoint) {
				continue
			}

			deliverable, deliverableErr := service.store.IsAreaDeliverableForMerchant(ctx, pgsqlc.IsAreaDeliverableForMerchantParams{
				MerchantID: request.MerchantID,
				AreaID:     area.ID,
			})
			if deliverableErr != nil {
				return pgsqlc.GetSessionAreaByMerchantAndSessionRow{}, domainerr.MatchPostgresError(deliverableErr)
			}
			if !deliverable {
				continue
			}

			areaID = area.ID
			resolved = true
			break
		}

		if !resolved {
			return pgsqlc.GetSessionAreaByMerchantAndSessionRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"coordinates": "outside known areas"}, errors.New("coordinates outside known areas"))
		}

		resolutionSource = "coordinates"
	}

	upsertErr := service.store.UpsertSessionArea(ctx, pgsqlc.UpsertSessionAreaParams{
		MerchantID:       request.MerchantID,
		SessionID:        request.SessionID,
		AreaID:           areaID,
		ResolutionSource: resolutionSource,
	})
	if upsertErr != nil {
		return pgsqlc.GetSessionAreaByMerchantAndSessionRow{}, domainerr.MatchPostgresError(upsertErr)
	}

	sessionArea, sessionAreaErr := service.store.GetSessionAreaByMerchantAndSession(ctx, pgsqlc.GetSessionAreaByMerchantAndSessionParams{
		MerchantID: request.MerchantID,
		SessionID:  request.SessionID,
	})
	if sessionAreaErr != nil {
		return pgsqlc.GetSessionAreaByMerchantAndSessionRow{}, domainerr.MatchPostgresError(sessionAreaErr)
	}

	return sessionArea, nil
}

func (service *ServiceManager) CheckDeliveryAvailability(ctx context.Context, merchantID uuid.UUID, sessionID uuid.UUID) (bool, *domainerr.DomainError) {
	sessionArea, err := service.store.GetSessionAreaByMerchantAndSession(ctx, pgsqlc.GetSessionAreaByMerchantAndSessionParams{
		MerchantID: merchantID,
		SessionID:  sessionID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, domainerr.MatchPostgresError(err)
	}

	deliverable, deliverableErr := service.store.IsAreaDeliverableForMerchant(ctx, pgsqlc.IsAreaDeliverableForMerchantParams{
		MerchantID: merchantID,
		AreaID:     sessionArea.AreaID,
	})
	if deliverableErr != nil {
		return false, domainerr.MatchPostgresError(deliverableErr)
	}

	return deliverable, nil
}
