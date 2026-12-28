terraform {
  required_providers {
    scutum = {
      source  = "Sovforge/scutum"
      version = "~> 0.1"
    }
  }
}

# Credentials can also be provided via the SCUTUM_ENDPOINT and SCUTUM_API_KEY
# environment variables instead of hardcoding them here.
provider "scutum" {
  endpoint = "https://scutum.example.com:8080"
  api_key  = var.scutum_api_key

  # Scutum generates a self-signed certificate by default. Point the provider
  # at it (or your CA) unless the hub has a publicly trusted certificate.
  # Also settable via SCUTUM_CA_FILE.
  ca_cert_file = "scutum-ca.crt"
}

variable "scutum_api_key" {
  description = "Scutum API key (Account → API keys) of a user with the admin role"
  sensitive   = true
}
