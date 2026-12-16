# Create User Registered Topic
resource "aws_sns_topic" "user_registered" {
  name = "${local.prefix}-user-registered"
}

resource "aws_sns_topic_subscription" "email" {
  topic_arn = aws_sns_topic.user_registered.arn
  protocol  = "email"
  endpoint  = var.notification_email
}
