resource "scutum_user" "ops_oncall" {
  username = "ops-oncall"
  password = var.ops_oncall_password
  roles    = ["operator"]
}

variable "ops_oncall_password" {
  description = "Password for the ops-oncall account (changing it rotates the password)"
  sensitive   = true
}
