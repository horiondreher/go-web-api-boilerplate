package v1

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/httperr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/httputils"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/ports"
)

type CreateAreaRequestDto struct {
	Name    string                 `json:"name" validate:"required"`
	City    string                 `json:"city" validate:"required"`
	Polygon []DeliveryZonePointDto `json:"polygon" validate:"required,min=3,dive"`
}

type CreateAreaResponseDto struct {
	ID      uuid.UUID              `json:"id"`
	Name    string                 `json:"name"`
	City    string                 `json:"city"`
	Polygon []DeliveryZonePointDto `json:"polygon"`
}

type CreateZoneRequestDto struct {
	Name    string   `json:"name" validate:"required"`
	City    string   `json:"city" validate:"required"`
	AreaIDs []string `json:"area_ids" validate:"required,min=1,dive,required,uuid"`
}

type CreateZoneResponseDto struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	City    string    `json:"city"`
	AreaIDs []string  `json:"area_ids"`
}

type AssignBranchServiceZonesRequestDto struct {
	ZoneIDs []string `json:"zone_ids" validate:"required,min=1,dive,required,uuid"`
}

type AssignBranchServiceZonesResponseDto struct {
	BranchID uuid.UUID `json:"branch_id"`
	ZoneIDs  []string  `json:"zone_ids"`
}

type AreaListItemResponseDto struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	City string    `json:"city"`
}

type SessionAreaCoordinatesDto struct {
	Lat float64 `json:"lat" validate:"gte=-90,lte=90"`
	Lng float64 `json:"lng" validate:"gte=-180,lte=180"`
}

type SetSessionAreaRequestDto struct {
	AreaID      *string                    `json:"area_id" validate:"omitempty,uuid"`
	Coordinates *SessionAreaCoordinatesDto `json:"coordinates"`
}

type SetSessionAreaResponseDto struct {
	SessionID        uuid.UUID `json:"session_id"`
	AreaID           uuid.UUID `json:"area_id"`
	ResolutionSource string    `json:"resolution_source"`
}

type CheckDeliveryAvailabilityRequestDto struct {
	SessionID string `json:"session_id" validate:"required,uuid"`
}

type CheckDeliveryAvailabilityResponseDto struct {
	Deliverable bool `json:"deliverable"`
}

func (adapter *HTTPAdapter) createArea(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	reqDto, err := httputils.Decode[CreateAreaRequestDto](r)
	if err != nil {
		return err
	}

	validationErr := validate.Struct(reqDto)
	if validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	area, serviceErr := adapter.userService.CreateArea(r.Context(), ports.NewArea{
		Name:    reqDto.Name,
		City:    reqDto.City,
		Polygon: mapDeliveryZonePointsToPort(reqDto.Polygon),
	})
	if serviceErr != nil {
		return serviceErr
	}

	polygon, polygonErr := decodeDeliveryZonePoints(area.PolygonPoints)
	if polygonErr != nil {
		return domainerr.NewDomainError(http.StatusInternalServerError, domainerr.InternalError, "invalid area polygon", polygonErr)
	}

	return httputils.Encode(w, r, http.StatusCreated, CreateAreaResponseDto{
		ID:      area.ID,
		Name:    area.Name,
		City:    area.City,
		Polygon: polygon,
	})
}

func (adapter *HTTPAdapter) createZone(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	merchantCtx, merchantErr := adapter.resolveMerchantFromRequest(r)
	if merchantErr != nil {
		return merchantErr
	}

	reqDto, err := httputils.Decode[CreateZoneRequestDto](r)
	if err != nil {
		return err
	}

	validationErr := validate.Struct(reqDto)
	if validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	areaIDs := make([]uuid.UUID, 0, len(reqDto.AreaIDs))
	for _, areaID := range reqDto.AreaIDs {
		parsedAreaID, parseErr := uuid.Parse(areaID)
		if parseErr != nil {
			return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"area_ids": "contains invalid uuid"}, parseErr)
		}
		areaIDs = append(areaIDs, parsedAreaID)
	}

	zone, serviceErr := adapter.userService.CreateZone(r.Context(), ports.NewZone{
		MerchantID: merchantCtx.MerchantID,
		Name:       reqDto.Name,
		City:       reqDto.City,
		AreaIDs:    areaIDs,
	})
	if serviceErr != nil {
		return serviceErr
	}

	return httputils.Encode(w, r, http.StatusCreated, CreateZoneResponseDto{
		ID:      zone.ID,
		Name:    zone.Name,
		City:    zone.City,
		AreaIDs: reqDto.AreaIDs,
	})
}

func (adapter *HTTPAdapter) assignBranchServiceZones(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	merchantCtx, merchantErr := adapter.resolveMerchantFromRequest(r)
	if merchantErr != nil {
		return merchantErr
	}

	branchID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"id": "The field must be a valid uuid"}, parseErr)
	}

	reqDto, err := httputils.Decode[AssignBranchServiceZonesRequestDto](r)
	if err != nil {
		return err
	}

	validationErr := validate.Struct(reqDto)
	if validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	zoneIDs := make([]uuid.UUID, 0, len(reqDto.ZoneIDs))
	for _, zoneID := range reqDto.ZoneIDs {
		parsedZoneID, zoneErr := uuid.Parse(zoneID)
		if zoneErr != nil {
			return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"zone_ids": "contains invalid uuid"}, zoneErr)
		}
		zoneIDs = append(zoneIDs, parsedZoneID)
	}

	serviceErr := adapter.userService.AssignBranchServiceZones(r.Context(), ports.AssignBranchZones{
		MerchantID: merchantCtx.MerchantID,
		BranchID:   branchID,
		ZoneIDs:    zoneIDs,
	})
	if serviceErr != nil {
		return serviceErr
	}

	return httputils.Encode(w, r, http.StatusOK, AssignBranchServiceZonesResponseDto{
		BranchID: branchID,
		ZoneIDs:  reqDto.ZoneIDs,
	})
}

func (adapter *HTTPAdapter) listAreas(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	areas, serviceErr := adapter.userService.ListAreas(r.Context(), uuid.Nil, r.URL.Query().Get("city"))
	if serviceErr != nil {
		return serviceErr
	}

	response := make([]AreaListItemResponseDto, 0, len(areas))
	for _, area := range areas {
		response = append(response, AreaListItemResponseDto{
			ID:   area.ID,
			Name: area.Name,
			City: area.City,
		})
	}

	return httputils.Encode(w, r, http.StatusOK, response)
}

func (adapter *HTTPAdapter) setSessionArea(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	merchantCtx, merchantErr := adapter.resolveMerchantFromRequest(r)
	if merchantErr != nil {
		return merchantErr
	}

	sessionID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"id": "The field must be a valid uuid"}, parseErr)
	}

	reqDto, err := httputils.Decode[SetSessionAreaRequestDto](r)
	if err != nil {
		return err
	}

	validationErr := validate.Struct(reqDto)
	if validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	manualSelection := reqDto.AreaID != nil
	coordinateSelection := reqDto.Coordinates != nil
	if manualSelection == coordinateSelection {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"area_id": "provide either area_id or coordinates", "coordinates": "provide either area_id or coordinates"}, errors.New("invalid session area payload"))
	}

	var areaID *uuid.UUID
	if reqDto.AreaID != nil {
		parsedAreaID, areaErr := uuid.Parse(*reqDto.AreaID)
		if areaErr != nil {
			return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"area_id": "The field must be a valid uuid"}, areaErr)
		}
		areaID = &parsedAreaID
	}

	var lat *float64
	var lng *float64
	if reqDto.Coordinates != nil {
		lat = &reqDto.Coordinates.Lat
		lng = &reqDto.Coordinates.Lng
	}

	sessionArea, serviceErr := adapter.userService.SetSessionArea(r.Context(), ports.SetSessionArea{
		MerchantID: merchantCtx.MerchantID,
		SessionID:  sessionID,
		AreaID:     areaID,
		Lat:        lat,
		Lng:        lng,
	})
	if serviceErr != nil {
		return serviceErr
	}

	return httputils.Encode(w, r, http.StatusOK, SetSessionAreaResponseDto{
		SessionID:        sessionArea.SessionID,
		AreaID:           sessionArea.AreaID,
		ResolutionSource: sessionArea.ResolutionSource,
	})
}

func (adapter *HTTPAdapter) checkDeliveryAvailability(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	merchantCtx, merchantErr := adapter.resolveMerchantFromRequest(r)
	if merchantErr != nil {
		return merchantErr
	}

	reqDto, err := httputils.Decode[CheckDeliveryAvailabilityRequestDto](r)
	if err != nil {
		return err
	}

	validationErr := validate.Struct(reqDto)
	if validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	sessionID, parseErr := uuid.Parse(reqDto.SessionID)
	if parseErr != nil {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"session_id": "The field must be a valid uuid"}, parseErr)
	}

	deliverable, serviceErr := adapter.userService.CheckDeliveryAvailability(r.Context(), merchantCtx.MerchantID, sessionID)
	if serviceErr != nil {
		return serviceErr
	}

	return httputils.Encode(w, r, http.StatusOK, CheckDeliveryAvailabilityResponseDto{Deliverable: deliverable})
}
