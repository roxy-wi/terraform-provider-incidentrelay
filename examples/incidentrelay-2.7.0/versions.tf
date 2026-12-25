terraform {
  required_providers {
    incidentrelay = {
      source  = "roxy-wi/incidentrelay"
      version = "~> 0.13.0"
    }
  }
}

provider "incidentrelay" {}
