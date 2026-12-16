package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/RicardoEmm/notification-system/internal/domain"
	"github.com/aws/aws-lambda-go/events"
)

type SubscriberHandler struct{}

func NewSuscriberHandler() *SubscriberHandler {
	return &SubscriberHandler{}
}

func (h *SubscriberHandler) Handle(ctx context.Context, event events.SNSEvent) error {
	for _, record := range event.Records {
		var event domain.UserRegisteredEvent

		if err := json.Unmarshal([]byte(record.SNS.Message), &event); err != nil {
			slog.Error("invalid sns message",
				"error", err,
				"message_id", record.SNS.MessageID,
			)
			return fmt.Errorf("unmarshal sns message: %w", err)
		}

		slog.Info("event processed successfully",
			"event", event.Event,
			"name", event.Name,
			"email", event.Email,
			"message_id", record.SNS.MessageID,
		)
	}

	return nil
}
