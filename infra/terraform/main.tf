terraform {
  required_version = "= 1.13.5"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "= 6.22.1"
    }
  }
}
provider "aws" {
  region                      = "us-east-1"
  skip_credentials_validation = true
  skip_requesting_account_id  = true
  skip_metadata_api_check     = true
  skip_region_validation      = true
  s3_use_path_style           = true
  endpoints {
    s3  = "https://127.0.0.1:9297"
    sqs = "https://127.0.0.1:9297"
    sts = "https://127.0.0.1:9297"
    iam = "https://127.0.0.1:9297"
  }
}
resource "aws_sqs_queue" "lab" {
  name = "ledger-guard-terraform-lab"
}
