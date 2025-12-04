terraform {
  required_providers {
    notes = {
      source  = "local/notes/notes"
      version = "0.1.0"
    }
  }
}

provider "notes" {
  api_base_url = "http://localhost:3000"
}

resource "notes_note" "example" {
  title   = "First Note from Terraform"
  content = "Created from Terraform and stored in Neon Postgres"
}
