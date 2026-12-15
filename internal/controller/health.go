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

package controller

import (
	chantico "chantico/api/v1alpha1"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type healthConditionResource interface {
	GetConditions() []metav1.Condition
	HealthConditions() []chantico.ConditionType
	UpdateStatusCondition(chantico.ConditionType, metav1.ConditionStatus, chantico.ConditionReason, string)
}

// initHealthConditions sets the health conditions to True until alerts arrive, or to Unknown when alerting is
// disabled. When alerting is enabled, it only sets missing or AlertingDisabled conditions; others are left to the
// alert webhook, so that reconciling a resource does not hide an alert that still fires.
func initHealthConditions(resource healthConditionResource, alerting bool) {
	for _, condition := range resource.HealthConditions() {
		if !alerting {
			resource.UpdateStatusCondition(condition, metav1.ConditionUnknown, chantico.ReasonAlertingDisabled, "Alerting is disabled")
			continue
		}
		existing := meta.FindStatusCondition(resource.GetConditions(), string(condition))
		if existing == nil || existing.Reason == string(chantico.ReasonAlertingDisabled) {
			resource.UpdateStatusCondition(condition, metav1.ConditionTrue, chantico.ReasonAwaitingAlert, "No health alert has fired")
		}
	}
}
