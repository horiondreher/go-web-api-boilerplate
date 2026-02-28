package v1

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/httperr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/httputils"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/ports"
)

type CreateCategoryRequestDto struct {
	Name string `json:"name" validate:"required"`
}

type CreateCategoryResponseDto struct {
	ID         uuid.UUID `json:"id"`
	MerchantID uuid.UUID `json:"merchant_id"`
	Name       string    `json:"name"`
}

type UpdateCategoryRequestDto struct {
	Name string `json:"name" validate:"required"`
}

func (adapter *HTTPAdapter) createCategory(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	merchantCtx, merchantErr := adapter.resolveMerchantFromRequest(r)
	if merchantErr != nil {
		return merchantErr
	}

	reqDto, err := httputils.Decode[CreateCategoryRequestDto](r)
	if err != nil {
		return err
	}
	if validationErr := validate.Struct(reqDto); validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	category, serviceErr := adapter.userService.CreateCategory(r.Context(), ports.NewCategory{
		MerchantID: merchantCtx.MerchantID,
		Name:       strings.TrimSpace(reqDto.Name),
	})
	if serviceErr != nil {
		return serviceErr
	}

	return httputils.Encode(w, r, http.StatusCreated, CreateCategoryResponseDto{
		ID:         category.ID,
		MerchantID: category.MerchantID,
		Name:       category.Name,
	})
}

func (adapter *HTTPAdapter) listCategories(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	merchantCtx, merchantErr := adapter.resolveMerchantFromRequest(r)
	if merchantErr != nil {
		return merchantErr
	}

	categories, serviceErr := adapter.userService.ListCategories(r.Context(), merchantCtx.MerchantID)
	if serviceErr != nil {
		return serviceErr
	}

	response := make([]CreateCategoryResponseDto, 0, len(categories))
	for _, category := range categories {
		response = append(response, CreateCategoryResponseDto{
			ID:         category.ID,
			MerchantID: category.MerchantID,
			Name:       category.Name,
		})
	}

	return httputils.Encode(w, r, http.StatusOK, response)
}

func (adapter *HTTPAdapter) updateCategory(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	merchantCtx, merchantErr := adapter.resolveMerchantFromRequest(r)
	if merchantErr != nil {
		return merchantErr
	}

	categoryID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"id": "The field must be a valid uuid"}, parseErr)
	}

	reqDto, err := httputils.Decode[UpdateCategoryRequestDto](r)
	if err != nil {
		return err
	}
	if validationErr := validate.Struct(reqDto); validationErr != nil {
		return httperr.MatchValidationError(validationErr)
	}

	category, serviceErr := adapter.userService.UpdateCategory(r.Context(), ports.UpdateCategory{
		MerchantID: merchantCtx.MerchantID,
		CategoryID: categoryID,
		Name:       strings.TrimSpace(reqDto.Name),
	})
	if serviceErr != nil {
		return serviceErr
	}

	return httputils.Encode(w, r, http.StatusOK, CreateCategoryResponseDto{
		ID:         category.ID,
		MerchantID: category.MerchantID,
		Name:       category.Name,
	})
}

func (adapter *HTTPAdapter) deleteCategory(w http.ResponseWriter, r *http.Request) *domainerr.DomainError {
	merchantCtx, merchantErr := adapter.resolveMerchantFromRequest(r)
	if merchantErr != nil {
		return merchantErr
	}

	categoryID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		return domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"id": "The field must be a valid uuid"}, parseErr)
	}

	if serviceErr := adapter.userService.DeleteCategory(r.Context(), merchantCtx.MerchantID, categoryID); serviceErr != nil {
		return serviceErr
	}

	return httputils.Encode(w, r, http.StatusOK, map[string]bool{"deleted": true})
}
