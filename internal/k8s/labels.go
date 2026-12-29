/*
Copyright 2025-2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package k8s

// ManagedResourceLabels are set on the resources that the controllers generate.
// The Prometheus resource selects them by the part-of label, which the chart's own
// resources share, because Helm overrides the managed-by label of chart resources.
// Keep in sync with the selectors in chart/templates/prometheus.yaml.
var ManagedResourceLabels = map[string]string{
	"app.kubernetes.io/managed-by": "chantico",
	"app.kubernetes.io/part-of":    "chantico",
}

var PrometheusRuleLabels = map[string]string{
	"app.kubernetes.io/managed-by":               "chantico",
	"app.kubernetes.io/part-of":                  "chantico",
	"chantico-project.github.io/prometheus-rule": "true",
}
