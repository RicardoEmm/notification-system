package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

type errorBody struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields,omitempty"`
	RequestID string            `json:"request_id"`
}

func JSON(status int, payload any) events.APIGatewayV2HTTPResponse {
	body, _ := json.Marshal(payload)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: status,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: string(body),
	}
}

func Error(status int, code, message, requestID string) events.APIGatewayV2HTTPResponse {
	return JSON(status, errorBody{
		Code:      code,
		Message:   message,
		RequestID: requestID,
	})
}

func ValidationError(fields map[string]string, requestID string) events.APIGatewayV2HTTPResponse {
	return JSON(http.StatusBadRequest, errorBody{
		Code:      "VALIDATION_ERROR",
		Message:   "Validation failed",
		Fields:    fields,
		RequestID: requestID,
	})
}
