package resttransport

import (
	"errors"
	"net/http"

	"github.com/eragon-mdi/wallet/internal/domain"
	"github.com/labstack/echo/v4"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details"`
}

var errMessagesByHTTPCode = map[int]string{
	http.StatusBadRequest:          "BAD_REQUEST",
	http.StatusUnprocessableEntity: "VALIDATION_ERROR",
	http.StatusInternalServerError: "Something went wrong. Pls try again later...",
	http.StatusNotFound:            "NO_DATA",
	http.StatusConflict:            "DATA_USED",
}

func errMessageByCode(code int) string {
	errMessage, ok := errMessagesByHTTPCode[code]
	if !ok {
		errMessage = "INTERNAL_ERROR"
	}

	return errMessage
}

var errCodes = []struct {
	Err  error
	Code int
}{
	{domain.ErrNotFound, http.StatusNotFound},
	{domain.ErrValidation, http.StatusUnprocessableEntity},
	{domain.ErrCantDecrease, http.StatusBadRequest},
	{domain.ErrTimeout, http.StatusNotFound},
}

func (restTransport) HTTPErrorHandler(err error, c echo.Context) {
	code := http.StatusInternalServerError
	details := err.Error()

	// ошибка трансортного слоя через echo.NewHTTPError
	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		code, details = extractFromHTTPError(httpErr)
		_ = c.JSON(code, ErrorResponse{
			Error:   errMessageByCode(code),
			Details: details,
		})
		return
	}

	// domain ошибки
	for _, e := range errCodes {
		if errors.Is(err, e.Err) {
			code = e.Code
			details = e.Err.Error()
			break
		}
	}

	_ = c.JSON(code, ErrorResponse{
		Error:   errMessageByCode(code),
		Details: details,
	})
}

func extractFromHTTPError(err *echo.HTTPError) (int, string) {
	code := err.Code
	details := err.Error()

	if msg, ok := err.Message.(string); ok {
		details = msg
	}

	return code, details
}
