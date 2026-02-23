package v1

import (
	"net/http"

	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/http/httputils"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
)

const (
	notFoundMessage         = "The requested resource was not found"
	methodNotAllowedMessage = "The request method is not allowed"
)

func notFoundResponse(w http.ResponseWriter, r *http.Request) {
	writeHTTPError(w, r, http.StatusNotFound, domainerr.NotFoundError, notFoundMessage)
}

func methodNotAllowedResponse(w http.ResponseWriter, r *http.Request) {
	writeHTTPError(w, r, http.StatusMethodNotAllowed, domainerr.MehodNotAllowedError, methodNotAllowedMessage)
}

func writeHTTPError(w http.ResponseWriter, r *http.Request, statusCode int, errorCode string, errorMsg string) {
	httpError := domainerr.HTTPErrorBody{
		Code:   errorCode,
		Errors: errorMsg,
	}

	_ = httputils.Encode(w, r, statusCode, httpError)
}
