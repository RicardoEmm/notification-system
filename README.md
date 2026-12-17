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

## Deployment

1. Build the lambda functions: `make build`
2. Create `envs/dev.tfvars` and replace the placeholder with your own AWS config.
3. Initialize Terraform: `terraform init`
4. Review the infraestructure changes: `terraform plan -var-file="envs/dev.tfvars"`
5. Deploy the infraestructure: `terraform apply -var-file="envs/dev.tfvars"`

## Destroy Infraestructure

To destroy all resources managed by Terraform: `terraform destroy -var-file="envs/dev.tfvars"`
