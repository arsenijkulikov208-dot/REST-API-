package response

import (
	"fmt"
	"github.com/go-playground/validator/v10"
)

type Response struct {
	Status  string      `json:"status"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

const (
	StatusOK = "ok"
	StatusError = "error"
)

func OK() Response {
	return Response{
		Status: StatusOK,
	}
}

func ValidationError(errs validator.ValidationErrors) Response {
	var errMessages []string

	for _, err := range errs {
		switch err.ActualTag() {
		case "required":
			errMessages = append(errMessages, fmt.Sprintf("field is required: %s", err.Field()))
		case "url":
			errMessages = append(errMessages, fmt.Sprintf("field must be a valid URL: %s", err.Field()))
		default:
			errMessages = append(errMessages, fmt.Sprintf("field validation failed: %s", err.Field()))
		}
	}

	return Response{
		Status:  StatusError,
		Message: "validation failed",
		Data:    errMessages,
	}
}