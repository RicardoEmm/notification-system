package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/RicardoEmm/notification-system/internal/handler"
	"github.com/RicardoEmm/notification-system/internal/publisher"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sns"
)

func main() {
	topicARN := os.Getenv("TOPIC_ARN")
	if topicARN == "" {
		slog.Error("TOPIC_ARN enviroment variable is required")
		os.Exit(1)
	}

	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		slog.Error("failed to load aws config", "error", err)
		os.Exit(1)
	}

	snsClient := sns.NewFromConfig(cfg)
	snsPublisher := publisher.NewSNSPublisher(snsClient, topicARN)
	h := handler.NewRegisterHandler(snsPublisher)

	lambda.Start(h.Handle)
}
