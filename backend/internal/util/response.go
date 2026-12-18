package util

import (
	"github.com/gin-gonic/gin"
)

// APIResponse is the standard envelope for successful API responses.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// APIErrorResponse is the standard envelope for error API responses.
type APIErrorResponse struct {
	Success bool        `json:"success"`
	Error   ErrorDetail `json:"error"`
}

// ErrorDetail holds machine-readable code, safe message, and optional field errors.
type ErrorDetail struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// RespondSuccess sends a JSON success response with the given status code.
func RespondSuccess(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// RespondError sends a JSON error response using centralized error mapping.
func RespondError(c *gin.Context, err error) {
	appErr := AsAppError(err)
	c.JSON(appErr.StatusCode, APIErrorResponse{
		Success: false,
		Error: ErrorDetail{
			Code:    appErr.Code,
			Message: appErr.Message,
		},
	})
}

// RespondValidationError sends a 400 Bad Request response with field-level details.
func RespondValidationError(c *gin.Context, message string, details map[string]string) {
	c.JSON(400, APIErrorResponse{
		Success: false,
		Error: ErrorDetail{
			Code:    "VALIDATION_ERROR",
			Message: message,
			Details: details,
		},
	})
}
