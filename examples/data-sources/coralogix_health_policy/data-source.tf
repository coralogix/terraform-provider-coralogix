data "coralogix_health_policy" "cpu" {
  name          = "Pod CPU utilization high"
  resource_type = "k8s_cluster_name:k8s_deployment_name:k8s_namespace_name"
}

output "health_policy_id" {
  value = data.coralogix_health_policy.cpu.id
}
