/*
Copyright 2025.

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

package v1alpha1

import (
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

type PhysicalMeasurementType string

const (
	PhysicalMeasurementTypeSNMP               PhysicalMeasurementType = "snmp"
	PhysicalMeasurementTypePrometheusExporter PhysicalMeasurementType = "prometheus-exporter"
)

var defaultPaths = map[PhysicalMeasurementType]string{
	PhysicalMeasurementTypePrometheusExporter: "/metrics",
	PhysicalMeasurementTypeSNMP:               "/snmp",
}

func DefaultMetricsPath(measurementType PhysicalMeasurementType) string {
	if path, ok := defaultPaths[measurementType]; ok {
		return path
	}
	return ""
}

// PhysicalMeasurementSpec defines the desired state of PhysicalMeasurement
// +kubebuilder:validation:XValidation:rule="self.type != \"snmp\" || (has(self.measurementDevice) && self.measurementDevice != \"\")",message="measurementDevice is required when type is snmp"
type PhysicalMeasurementSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// +kubebuilder:default:=snmp
	// +kubebuilder:validation:Enum=snmp;prometheus-exporter;
	Type PhysicalMeasurementType `json:"type"`
	Ip   string                  `json:"ip"`
	// MetricsPath is the HTTP path scraped for this measurement.
	// +kubebuilder:validation:Pattern=`^(/[^/].*|/)$`
	MetricsPath       string `json:"metricsPath,omitempty"`
	MeasurementDevice string `json:"measurementDevice,omitempty"`

	// AdditionalLabels are applied directly to the prometheus time series for this resource to
	// add additional identification information. If a label conflicts with existing labels, the additional label is skipped.
	// +optional
	AdditionalLabels map[string]string `json:"additionalLabels,omitempty"`
}

// PhysicalMeasurementStatus defines the observed state of PhysicalMeasurement
type PhysicalMeasurementStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	ObservedGeneration int64              `json:"observedGeneration,omitempty"`
	Conditions         []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Reason",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].reason`
// +kubebuilder:printcolumn:name="ScrapeConfigLoaded",type=string,JSONPath=`.status.conditions[?(@.type=="ScrapeConfigLoaded")].status`
// +kubebuilder:printcolumn:name="EndpointReachable",type=string,JSONPath=`.status.conditions[?(@.type=="EndpointReachable")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// PhysicalMeasurement is the Schema for the physicalmeasurements API
type PhysicalMeasurement struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PhysicalMeasurementSpec   `json:"spec,omitempty"`
	Status PhysicalMeasurementStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// PhysicalMeasurementList contains a list of PhysicalMeasurement
type PhysicalMeasurementList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []PhysicalMeasurement `json:"items"`
}

const (
	PhysicalMeasurementFinalizer = "physicalmeasurement.chantico-project.github.io/finalizer"
)

// GetConditions and SetConditions implement the cluster-api conditions.Setter, so that the patch helper merges
// conditions per type instead of overwriting conditions set concurrently by the alert webhook.
func (m *PhysicalMeasurement) GetConditions() []metav1.Condition { return m.Status.Conditions }

func (m *PhysicalMeasurement) SetConditions(conditions []metav1.Condition) {
	m.Status.Conditions = conditions
}

// HealthConditions are the condition types set by Prometheus alerts.
func (m *PhysicalMeasurement) HealthConditions() []ConditionType {
	return []ConditionType{ConditionScrapeConfigLoaded, ConditionEndpointReachable}
}

func (m *PhysicalMeasurement) UpdateStatusCondition(t ConditionType, s metav1.ConditionStatus, reason ConditionReason, msg string) {
	meta.SetStatusCondition(&m.Status.Conditions, metav1.Condition{
		Type: string(t), Status: s, Reason: string(reason), Message: msg,
		ObservedGeneration: m.GetGeneration(),
	})
}

func init() {
	SchemeBuilder.Register(&PhysicalMeasurement{}, &PhysicalMeasurementList{})
}

const (
	EndpointRequeueDelay = 30 * time.Second
)
