data "vulnesis_kinds" "all" {}

output "served_kinds" {
  value = [for k in data.vulnesis_kinds.all.kinds : k.kind]
}
