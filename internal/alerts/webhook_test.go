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

package alerts

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	chantico "chantico/api/v1alpha1"
	"chantico/internal/testutil"

	"github.com/go-logr/logr"
	eventsv1 "k8s.io/api/events/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func setupWebhookTest(t *testing.T) (*Handler, *chantico.DataCenterResource) {
	t.Helper()
	resource := &chantico.DataCenterResource{ObjectMeta: metav1.ObjectMeta{Name: "rack", Namespace: "chantico"}}
	resource.UpdateStatusCondition(chantico.ConditionReady, metav1.ConditionTrue, chantico.ReasonReconciled, "")
	resource.UpdateStatusCondition(chantico.ConditionRecordingRuleHealthy, metav1.ConditionTrue, chantico.ReasonReconciled, "")
	kubeClient := testutil.NewFakeClientBuilder(t, chantico.AddToScheme).
		WithStatusSubresource(&chantico.DataCenterResource{}).
		WithObjects(resource).
		Build()
	return &Handler{Client: kubeClient, Log: logr.Discard(), Recorder: events.NewFakeRecorder(10)}, resource
}

func expectEvent(t *testing.T, handler *Handler, want string) {
	t.Helper()
	select {
	case got := <-handler.Recorder.(*events.FakeRecorder).Events:
		if got != want {
			t.Errorf("event = %q, want %q", got, want)
		}
	default:
		t.Errorf("no event, want %q", want)
	}
}

func alertJSON(status, condition, summary string) string {
	return `{"status":"` + status + `","labels":{"alertname":"Test","chantico_kind":"DataCenterResource",` +
		`"chantico_name":"rack","namespace":"chantico","chantico_condition":"` + condition + `"},` +
		`"annotations":{"summary":"` + summary + `"}}`
}

func postAlerts(t *testing.T, handler *Handler, alerts ...string) int {
	t.Helper()
	body := `{"version":"4","status":"firing","alerts":[` + strings.Join(alerts, ",") + `]}`
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, WebhookPath, strings.NewReader(body)))
	return recorder.Code
}

func healthCondition(t *testing.T, handler *Handler, resource *chantico.DataCenterResource) *metav1.Condition {
	t.Helper()
	stored := &chantico.DataCenterResource{}
	if err := handler.Client.Get(t.Context(), client.ObjectKeyFromObject(resource), stored); err != nil {
		t.Fatal(err)
	}
	if !meta.IsStatusConditionTrue(stored.Status.Conditions, string(chantico.ConditionReady)) {
		t.Errorf("webhook changed a controller condition: %v", stored.Status.Conditions)
	}
	return meta.FindStatusCondition(stored.Status.Conditions, string(chantico.ConditionRecordingRuleHealthy))
}

func TestWebhook_FiringAndResolved(t *testing.T) {
	handler, resource := setupWebhookTest(t)
	condition := string(chantico.ConditionRecordingRuleHealthy)

	if code := postAlerts(t, handler, alertJSON("firing", condition, "no data"), alertJSON("resolved", condition, "failing")); code != http.StatusOK {
		t.Fatalf("status code = %d", code)
	}
	got := healthCondition(t, handler, resource)
	if got.Status != metav1.ConditionFalse || got.Reason != string(chantico.ReasonAlertFiring) || got.Message != "no data" {
		t.Fatalf("unexpected condition after firing alert: %+v", got)
	}
	expectEvent(t, handler, "Warning AlertFiring RecordingRuleHealthy: no data")

	if code := postAlerts(t, handler, alertJSON("resolved", condition, "no data")); code != http.StatusOK {
		t.Fatalf("status code = %d", code)
	}
	got = healthCondition(t, handler, resource)
	if got.Status != metav1.ConditionTrue || got.Reason != string(chantico.ReasonAlertResolved) {
		t.Fatalf("unexpected condition after resolved alert: %+v", got)
	}
	expectEvent(t, handler, "Normal AlertResolved RecordingRuleHealthy: Health alert resolved")
}

func TestWebhook_EventSeriesPerMessage(t *testing.T) {
	handler, _ := setupWebhookTest(t)
	clientset := fake.NewClientset()
	broadcaster := events.NewBroadcaster(&events.EventSinkImpl{Interface: clientset.EventsV1()})
	broadcaster.StartRecordingToSink(t.Context().Done())
	t.Cleanup(broadcaster.Shutdown)
	handler.Recorder = broadcaster.NewRecorder(handler.Client.Scheme(), "test")
	condition := string(chantico.ConditionRecordingRuleHealthy)

	// Each event is awaited before the next notification, since the broadcaster records them concurrently.
	for _, step := range []struct {
		summary string
		counts  []int32
	}{
		{"no data", []int32{1}},
		{"no data", []int32{2}},
		{"failing", []int32{2, 1}},
	} {
		if code := postAlerts(t, handler, alertJSON("firing", condition, step.summary)); code != http.StatusOK {
			t.Fatalf("status code = %d", code)
		}
		err := wait.PollUntilContextTimeout(t.Context(), 10*time.Millisecond, 5*time.Second, true, func(ctx context.Context) (bool, error) {
			list, err := clientset.EventsV1().Events("chantico").List(ctx, metav1.ListOptions{})
			if err != nil {
				return false, err
			}
			slices.SortFunc(list.Items, func(a, b eventsv1.Event) int { return a.EventTime.Compare(b.EventTime.Time) })
			counts := make([]int32, len(list.Items))
			for i, event := range list.Items {
				counts[i] = 1
				if event.Series != nil {
					counts[i] = event.Series.Count
				}
			}
			return slices.Equal(counts, step.counts), nil
		})
		if err != nil {
			t.Fatalf("events after %q did not reach counts %v: %v", step.summary, step.counts, err)
		}
	}
}

func TestWebhook_IgnoresUnknownTargets(t *testing.T) {
	handler, resource := setupWebhookTest(t)
	missing := strings.Replace(alertJSON("firing", string(chantico.ConditionRecordingRuleHealthy), "x"), `"rack"`, `"missing"`, 1)
	notHealth := alertJSON("firing", string(chantico.ConditionReady), "x")
	unlabelled := `{"status":"firing","labels":{"alertname":"Other"}}`

	if code := postAlerts(t, handler, missing, notHealth, unlabelled); code != http.StatusOK {
		t.Fatalf("status code = %d", code)
	}
	if got := healthCondition(t, handler, resource); got.Status != metav1.ConditionTrue {
		t.Fatalf("unexpected condition: %+v", got)
	}
}

func TestWebhook_RejectsInvalidRequests(t *testing.T) {
	handler, _ := setupWebhookTest(t)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, WebhookPath, nil))
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET status code = %d", recorder.Code)
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, WebhookPath, strings.NewReader("{")))
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("invalid payload status code = %d", recorder.Code)
	}
}
