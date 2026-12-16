package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/RicardoEmm/notification-system/internal/domain"
	"github.com/RicardoEmm/notification-system/internal/dto"
	"github.com/RicardoEmm/notification-system/internal/httpx"
	"github.com/aws/aws-lambda-go/events"
)

type EventPublisher interface {
	Publish(ctx context.Context, event domain.UserRegisteredEvent) error
}

type RegisterHandler struct {
	publisher EventPublisher
}

func NewRegisterHandler(p EventPublisher) *RegisterHandler {
	return &RegisterHandler{publisher: p}
}

func (h *RegisterHandler) Handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	requestID := req.RequestContext.RequestID

	body := req.Body
	if req.IsBase64Encoded {
		decoded, err := base64.StdEncoding.DecodeString(body)
		if err != nil {
			return httpx.Error(
				http.StatusBadRequest,
				"INVALID_JSON",
				"Invalid JSON",
				requestID,
			), nil
		}
		body = string(decoded)
	}

	var in dto.RegisterRequest
	if err := json.Unmarshal([]byte(body), &in); err != nil {
		return httpx.Error(
			http.StatusBadRequest,
			"INVALID_JSON",
			"Invalid JSON",
			requestID,
		), nil
	}

	input := domain.RegisterInput{Name: in.Name, Email: in.Email}
	clean, err := input.Normalize()
	if err != nil {
		return mapError(err, requestID)
	}

	event := domain.NewUserRegisteredEvent(clean.Name, clean.Email)
	if err := h.publisher.Publish(ctx, event); err != nil {
		slog.Error("failed to publish event", "error", err, "request_id", requestID)
		return httpx.Error(
			http.StatusInternalServerError,
			"PUBLISH_FAILED",
			"Could not send notification",
			requestID,
		), nil
	}

	return httpx.JSON(http.StatusOK, dto.RegisterResponse{
		Message: "User registered and notification sent",
	}), nil
}

func mapError(err error, requestID string) (events.APIGatewayV2HTTPResponse, error) {
	var vErr *domain.ValidationError
	if errors.As(err, &vErr) {
		return httpx.ValidationError(vErr.Fields, requestID), nil
	}
	slog.Error("unexpected error normalizing input", "error", err, "request_id", requestID)
	return httpx.Error(
		http.StatusInternalServerError,
		"INTER_ERROR",
		"Internal Error",
		requestID,
	), nil
}
