# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_devopsagent_association" "test" {
  agent_space_id = var.DEVOPSAGENT_ASSOCIATION_AGENT_SPACE_ID
  service_id     = "aws"

  configuration {
    source_aws {
      account_id         = var.DEVOPSAGENT_ASSOCIATION_SOURCE_ACCOUNT_ID
      account_type       = "source"
      assumable_role_arn = var.DEVOPSAGENT_ASSOCIATION_SOURCE_ROLE_ARN
    }
  }
}

variable "rName" {
  description = "Name for resource"
  type        = string
  nullable    = false
}

variable "DEVOPSAGENT_ASSOCIATION_AGENT_SPACE_ID" {
  type     = string
  nullable = false
}

variable "DEVOPSAGENT_ASSOCIATION_SOURCE_ACCOUNT_ID" {
  type     = string
  nullable = false
}

variable "DEVOPSAGENT_ASSOCIATION_SOURCE_ROLE_ARN" {
  type     = string
  nullable = false
}
