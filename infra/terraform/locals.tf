locals {
  prefix = "${var.project_name}-${var.environment}"

  lambas = {
    health = { method = "ANY", path = "/health" }
  }
}
