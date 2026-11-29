# Every argument the kind supports. From config-schemas examples/GuardianSubscription/advanced.yaml.

resource "vulnesis_guardian_subscription" "default" {
  max_monthly_amount_cents = 20000
  pack                     = "guardian_25"
  promotion_code           = "LAUNCH-2026"
  annotations = {
    note = "Delete releases this from IaC; billing continues until cancelled in the console."
  }
}
