resource "ferriskey_user" "alice" {
  realm          = "acme"
  username       = "alice"
  email          = "alice@acme.example"
  email_verified = true
  firstname      = "Alice"
  lastname       = "Liddell"
  enabled        = true

  required_actions = ["verify_email"]

  # Write-only (Terraform >= 1.11): never stored in the plan or the state.
  # Change password_trigger to send a new password.
  password_wo      = var.alice_password
  password_trigger = "1"
}
