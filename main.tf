terraform {
  cloud {
    organization = "my-org"

    workspaces {
      name = "hydrozen"
    }
  }

  required_providers {
    hydrozen = {
      source  = "hydrozen/hydrozen"
      version = "0.1.0"
    }
  }
}

provider "hydrozen" {
  api_key = var.api_key
}

variable "api_key" {
  type      = string
  sensitive = true
}

resource "hydrozen_monitor" "test" {
  name     = "Easy Cloud Monitor"
  type     = "http"
  url      = "https://google.com"
  interval = 60
}
