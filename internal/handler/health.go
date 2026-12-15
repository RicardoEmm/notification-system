package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/RicardoEmm/notification-system/internal/dto"
	"github.com/RicardoEmm/notification-system/internal/httpx"
	"github.com/aws/aws-lambda-go/events"
)

type HealthHandler struct{}

func NewHealtHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	if req.RequestContext.HTTP.Method != http.MethodGet {
		return httpx.Error(
			http.StatusMethodNotAllowed,
			"METHOD_NOT_ALLOWED",
			"Method not allowed",
			req.RequestContext.RequestID,
		), nil
	}

	return httpx.JSON(http.StatusOK, dto.HealthResponse{
		Status:    "ok",
		Service:   "notification-system",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}), nil
}
