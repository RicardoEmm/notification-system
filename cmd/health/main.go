package main

import (
	"github.com/RicardoEmm/notification-system/internal/handler"
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	h := handler.NewHealtHandler()

	lambda.Start(h.Handle)
}
