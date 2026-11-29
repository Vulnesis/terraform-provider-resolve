# Only the arguments the kind requires. From config-schemas examples/GuardianSubscription/minimal.yaml.

resource "vulnetix_guardian_subscription" "default" {
  max_monthly_amount_cents = 9900
  pack                     = "guardian_5"
}
