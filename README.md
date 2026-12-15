# AWS Notification System

## Overview

A serverless notification system built with AWS Lambda, Amazon API Gateway, and Amazon SNS.

The application simulates user registration and publishes an event to an SNS topic. SNS distributes
the event to multiple suscribers, allowing different componentes to processs notifications independently.

## Objetives

- Understand the Publish/Suscribe `(Pub/Sub)` messaging pattern.
- Implement event-driven communication using Amazon SNS.
- Build serverlesss application with AWS Lambda.
- Expose HTTP endpoints usgin Amazon API Gateway.
- Decouple application components through asynchronous messaging.

## Architecture

1. **Amazon API Gateway**: exposes the HTTP endpoint.
2. **AWS Lambda (Pub)**: handles user registration and publishes events.
3. **Amazon SNS**: distributes published messages to suscribers.
4. **AWS Lambda (Sub)**: processes user registration events.

## Endpoint

| Method | Endpoint    | Description                                          |
| ------ | ----------- | ---------------------------------------------------- |
| POST   | `/register` | Registers a user and publishes a notification event. |

## Example Request

```JSON
{
    "name": "Ricardo Emmanuel",
    "email": "ricardo@email.com"
}
```

## Example Response

```JSON
{
    "message": "user registered and notification sent"
}
```

## SNS Event

```JSON
{
    "event": "USER_REGISTRATION",
    "name": "Ricardo Emmanuel",
    "email": "ricardo@email.com"
}
```

## Technologies

- **Go**
- **AWS Lambda**
- **API Gateway**
- **Amazon SNS**
- **Terraform**
