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

package controller

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	chantico "chantico/api/v1alpha1"
	ch "chantico/internal/k8s"
	"chantico/internal/snmp"
	"chantico/internal/steps"
	"chantico/internal/testutil"

	config "chantico/internal/configuration"
	md "chantico/internal/measurementdevice"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	yaml "go.yaml.in/yaml/v2"
)

const (
	TestMeasurementDeviceName = "tno"
	ChanticoNamespace         = "chantico"
)

func newReconciler(t *testing.T, objs ...runtime.Object) *MeasurementDeviceReconciler {
	t.Helper()

	c := testutil.NewFakeClientBuilder(t, chantico.AddToScheme, corev1.AddToScheme, appsv1.AddToScheme, batchv1.AddToScheme).
		WithRuntimeObjects(objs...).
		Build()

	t.Setenv(config.ChanticoNamespaceEnv, ChanticoNamespace)
	previousEnv := config.ValidatedEnv
	config.ValidatedEnv.PodNamespace = ChanticoNamespace
	t.Cleanup(func() { config.ValidatedEnv = previousEnv })

	return &MeasurementDeviceReconciler{
		Client: c,
		Scheme: c.Scheme(),
		Jobs:   md.SNMPGeneratorJobBuilder{},
	}
}

func TestReconcileGeneratorSecret(t *testing.T) {
	measurementDevice := &chantico.MeasurementDevice{
		ObjectMeta: metav1.ObjectMeta{
			Name: TestMeasurementDeviceName, Namespace: ChanticoNamespace,
			UID: types.UID("dev-1"),
		},
		Spec: chantico.MeasurementDeviceSpec{
			AuthFrom: &ch.SecretConfigMapSelector{Value: ""},
			Walks:    []string{"1.3.6.1"},
		},
	}
	r := newReconciler(t, measurementDevice)
	key := types.NamespacedName{Name: md.GeneratorSecretName(measurementDevice.Name), Namespace: ChanticoNamespace}

	// First run: creates the Secret, owned by the device.
	res := r.reconcileGeneratorSecret(context.Background(), measurementDevice)
	if res.Action == steps.ActionError {
		t.Fatalf("first reconcileGeneratorSecret errored: %v", res.Err)
	}
	first := &corev1.Secret{}
	if err := r.Get(context.Background(), key, first); err != nil {
		t.Fatalf("expected Secret %s: %v", key, err)
	}
	if string(first.Data[md.GeneratorConfigKey]) == "" {
		t.Fatalf("Secret has no %q entry: %+v", md.GeneratorConfigKey, first.Data)
	}
	if len(first.Data) != 1 {
		t.Fatal("generator Secret must contain only the generator configuration")
	}
	if !metav1.IsControlledBy(first, measurementDevice) {
		t.Fatalf("Secret is not controlled by the measurement device: %+v", first.OwnerReferences)
	}
	if first.Labels[ch.TypeLabelKey] != ch.TypeValueGenerator {
		t.Fatalf("generator Secret misses type label: %v", first.Labels)
	}
	if first.Labels[md.MeasurementDeviceUIDLabel] != string(measurementDevice.UID) {
		t.Fatalf("generator Secret misses device UID label: %v", first.Labels)
	}
	first.Labels["external-label"] = "preserved"
	if err := r.Update(context.Background(), first); err != nil {
		t.Fatal(err)
	}

	// Second run should not change anything.
	res = r.reconcileGeneratorSecret(context.Background(), measurementDevice)
	if res.Action == steps.ActionError {
		t.Fatalf("second reconcileGeneratorSecret errored: %v", res.Err)
	}
	second := &corev1.Secret{}
	if err := r.Get(context.Background(), key, second); err != nil {
		t.Fatal(err)
	}
	if first.ResourceVersion != second.ResourceVersion {
		t.Fatalf("Secret changed on idempotent run: %q -> %q", first.ResourceVersion, second.ResourceVersion)
	}
	if second.Labels["external-label"] != "preserved" {
		t.Fatal("Secret application must preserve external labels")
	}

	// A changed spec updates the Secret.
	measurementDevice.Spec.Walks = []string{"1.3.6.1", "1.3.6.2"}
	if res = r.reconcileGeneratorSecret(context.Background(), measurementDevice); res.Action == steps.ActionError {
		t.Fatalf("third reconcileGeneratorSecret errored: %v", res.Err)
	}
	third := &corev1.Secret{}
	if err := r.Get(context.Background(), key, third); err != nil {
		t.Fatal(err)
	}
	if string(third.Data[md.GeneratorConfigKey]) == string(second.Data[md.GeneratorConfigKey]) {
		t.Fatalf("Secret not updated after spec change: %q", string(third.Data[md.GeneratorConfigKey]))
	}
	third.OwnerReferences[0].Name = "another-device"
	third.OwnerReferences[0].UID = "another-device"
	if err := r.Update(context.Background(), third); err != nil {
		t.Fatal(err)
	}
	var ownerError *controllerutil.AlreadyOwnedError
	if res = r.reconcileGeneratorSecret(context.Background(), measurementDevice); res.Action != steps.ActionError || !errors.As(res.Err, &ownerError) {
		t.Fatalf("expected Secret ownership conflict: %+v", res)
	}
}

// snmpFragment returns a fragment Secret as written by the generator Job. Its UID label is "uid-<name>".
func snmpFragment(name, namespace string, content string) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      md.SnmpFragmentSecretName(name),
			Namespace: namespace,
			Labels: map[string]string{
				ch.TypeLabelKey:              ch.TypeValueSNMPFragment,
				md.MeasurementDeviceUIDLabel: "uid-" + name,
			},
		},
		Data: map[string][]byte{md.SnmpConfigKey: []byte(content)},
	}
}

func TestAdoptSNMPFragment(t *testing.T) {
	ctx := context.Background()
	device := &chantico.MeasurementDevice{ObjectMeta: metav1.ObjectMeta{
		Name: TestMeasurementDeviceName, Namespace: ChanticoNamespace, UID: "uid-tno",
	}}
	fragment := snmpFragment(TestMeasurementDeviceName, ChanticoNamespace, "auths: {foo: {version: 3}}\n")
	r := newReconciler(t, fragment)
	key := client.ObjectKeyFromObject(fragment)

	if res := r.adoptSNMPFragment(ctx, device); res.Action != steps.ActionContinue {
		t.Fatalf("adopt: %+v", res)
	}
	stored := &corev1.Secret{}
	if err := r.Get(ctx, key, stored); err != nil {
		t.Fatal(err)
	}
	if !metav1.IsControlledBy(stored, device) {
		t.Fatalf("fragment not controlled by device: %+v", stored.OwnerReferences)
	}
	if string(stored.Data[md.SnmpConfigKey]) != "auths: {foo: {version: 3}}\n" {
		t.Fatalf("adoption must not change fragment content: %q", stored.Data[md.SnmpConfigKey])
	}

	// Adopting again is a no-op.
	if res := r.adoptSNMPFragment(ctx, device); res.Action != steps.ActionContinue {
		t.Fatalf("second adopt: %+v", res)
	}
}

func TestAdoptSNMPFragmentErrors(t *testing.T) {
	ctx := context.Background()
	device := &chantico.MeasurementDevice{ObjectMeta: metav1.ObjectMeta{
		Name: TestMeasurementDeviceName, Namespace: ChanticoNamespace, UID: "uid-tno",
	}}

	t.Run("missing fragment", func(t *testing.T) {
		r := newReconciler(t)
		res := r.adoptSNMPFragment(ctx, device)
		if res.Action != steps.ActionError || !apierrors.IsNotFound(res.Err) {
			t.Fatalf("expected NotFound error, got %+v", res)
		}
	})

	t.Run("foreign UID label", func(t *testing.T) {
		foreign := snmpFragment(TestMeasurementDeviceName, ChanticoNamespace, "auths: {}\n")
		foreign.Labels[md.MeasurementDeviceUIDLabel] = "another-device"
		r := newReconciler(t, foreign)
		if res := r.adoptSNMPFragment(ctx, device); res.Action != steps.ActionError {
			t.Fatalf("expected ownership error, got %+v", res)
		}
		stored := &corev1.Secret{}
		if err := r.Get(ctx, client.ObjectKeyFromObject(foreign), stored); err != nil {
			t.Fatal(err)
		}
		if len(stored.OwnerReferences) != 0 {
			t.Fatalf("foreign fragment must not be adopted: %+v", stored.OwnerReferences)
		}
	})

	t.Run("controlled by another owner", func(t *testing.T) {
		owned := snmpFragment(TestMeasurementDeviceName, ChanticoNamespace, "auths: {}\n")
		owned.OwnerReferences = []metav1.OwnerReference{{
			APIVersion: "v1", Kind: "Other", Name: "other", UID: "other-uid", Controller: ptr.To(true),
		}}
		r := newReconciler(t, owned)
		var ownerError *controllerutil.AlreadyOwnedError
		if res := r.adoptSNMPFragment(ctx, device); res.Action != steps.ActionError || !errors.As(res.Err, &ownerError) {
			t.Fatalf("expected AlreadyOwned error, got %+v", res)
		}
	})
}

func TestReconcileDeletionRejectsForeignFragment(t *testing.T) {
	ctx := context.Background()
	device := &chantico.MeasurementDevice{ObjectMeta: metav1.ObjectMeta{
		Name: TestMeasurementDeviceName, Namespace: ChanticoNamespace, UID: "uid-tno",
	}}
	foreign := snmpFragment(TestMeasurementDeviceName, ChanticoNamespace, "auths: {}\n")
	foreign.Labels[md.MeasurementDeviceUIDLabel] = "another-device"
	r := newReconciler(t, foreign)
	if err := r.deleteSNMPFragment(ctx, device); err != nil {
		t.Fatalf("deleteSNMPFragment: %v", err)
	}
	if err := r.Get(ctx, client.ObjectKeyFromObject(foreign), &corev1.Secret{}); err != nil {
		t.Fatalf("fragment of another device was deleted: %v", err)
	}
}

func TestReconcileMergedSNMPFile(t *testing.T) {
	r := newReconciler(t,
		snmpFragment("a", ChanticoNamespace, "auths: {foo: {version: 3}}\nmodules: {foo: {walk: [1.3]}}\n"),
		snmpFragment("b", ChanticoNamespace, "auths: {bar: {version: 3}}\nmodules: {bar: {walk: [1.4]}}\n"),
		// Not a fragment: must not end up in the merged config.
		&corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      md.GeneratorSecretName("a"),
				Namespace: ChanticoNamespace,
				Labels:    map[string]string{ch.TypeLabelKey: ch.TypeValueGenerator},
			},
			Data: map[string][]byte{md.GeneratorConfigKey: []byte("auths: {other: {version: 3}}\n")},
		},
	)

	measurementDevice := &chantico.MeasurementDevice{ObjectMeta: metav1.ObjectMeta{Name: TestMeasurementDeviceName, Namespace: ChanticoNamespace}}
	if res := r.reconcileMergedSNMPFile(context.Background(), measurementDevice); res.Action == steps.ActionError {
		t.Fatalf("reconcileMergedSNMPFile errored: %v", res.Err)
	}

	key := types.NamespacedName{Name: md.MergedSecretName, Namespace: ChanticoNamespace}
	merged := &corev1.Secret{}
	if err := r.Get(context.Background(), key, merged); err != nil {
		t.Fatalf("expected merged Secret %s: %v", key, err)
	}
	if merged.Labels[ch.TypeLabelKey] != ch.TypeValueMergedSNMP {
		t.Fatalf("merged Secret misses type label: %v", merged.Labels)
	}
	var out snmp.MergedConfig
	if err := yaml.Unmarshal(merged.Data[md.SnmpConfigKey], &out); err != nil {
		t.Fatalf("unmarshal merged config: %v", err)
	}
	for _, name := range []string{"foo", "bar"} {
		if _, ok := out.Auths[name]; !ok {
			t.Errorf("auth %q missing from merged config: %v", name, out.Auths)
		}
	}
	if _, ok := out.Auths["other"]; ok {
		t.Errorf("generator config leaked into merged config: %v", out.Auths)
	}

	// The reload hash matches the merged content.
	want, err := r.mergedSNMPConfig(context.Background(), measurementDevice)
	if err != nil {
		t.Fatal(err)
	}
	if snmp.Hash(merged.Data[md.SnmpConfigKey]) != snmp.Hash(want) {
		t.Fatalf("merged Secret content does not match mergedSNMPConfig output")
	}
}

func TestEnsureMergedSNMPConfig(t *testing.T) {
	ctx := context.Background()
	r := newReconciler(t)

	if err := EnsureMergedSNMPConfig(ctx, r.Client, r.Client, ChanticoNamespace); err != nil {
		t.Fatalf("EnsureMergedSNMPConfig: %v", err)
	}

	key := types.NamespacedName{Name: md.MergedSecretName, Namespace: ChanticoNamespace}
	secret := &corev1.Secret{}
	if err := r.Get(ctx, key, secret); err != nil {
		t.Fatalf("get initial merged Secret: %v", err)
	}
	if secret.Labels[ch.TypeLabelKey] != ch.TypeValueMergedSNMP {
		t.Fatalf("initial merged Secret misses type label: %v", secret.Labels)
	}
	if len(secret.Data[md.SnmpConfigKey]) == 0 {
		t.Fatal("initial merged Secret has no SNMP config")
	}
	var merged snmp.MergedConfig
	if err := yaml.Unmarshal(secret.Data[md.SnmpConfigKey], &merged); err != nil {
		t.Fatalf("unmarshal initial SNMP config: %v", err)
	}
	if len(merged.Auths) != 0 || len(merged.Modules) != 0 {
		t.Fatalf("initial SNMP config should be empty, got %+v", merged)
	}

	secret.Data[md.SnmpConfigKey] = []byte("existing config")
	if err := r.Update(ctx, secret); err != nil {
		t.Fatalf("set existing SNMP config: %v", err)
	}
	if err := EnsureMergedSNMPConfig(ctx, r.Client, r.Client, ChanticoNamespace); err != nil {
		t.Fatalf("EnsureMergedSNMPConfig on existing Secret: %v", err)
	}
	if err := r.Get(ctx, key, secret); err != nil {
		t.Fatalf("get existing merged Secret: %v", err)
	}
	if got := string(secret.Data[md.SnmpConfigKey]); got != "existing config" {
		t.Fatalf("existing SNMP config was overwritten: %q", got)
	}
}

func TestCreateGeneratorJob(t *testing.T) {
	ctx := context.Background()
	device := &chantico.MeasurementDevice{ObjectMeta: metav1.ObjectMeta{
		Name: TestMeasurementDeviceName, Namespace: ChanticoNamespace, UID: "device-1", Generation: 7,
	}}
	reconciler := newReconciler(t)
	if result := reconciler.createGeneratorJob(ctx, device); result.Err != nil || result.Action != steps.ActionStop {
		t.Fatalf("create job: %+v", result)
	}
	stored := &batchv1.Job{}
	if err := reconciler.Get(ctx, client.ObjectKeyFromObject(device), stored); err != nil {
		t.Fatal(err)
	}
	if !metav1.IsControlledBy(stored, device) || stored.Annotations[md.GenerationAnnotation] != "7" {
		t.Fatalf("unexpected stored job: %+v", stored.ObjectMeta)
	}
	if len(stored.Labels) != 0 {
		t.Fatalf("unexpected Job labels: %v", stored.Labels)
	}
	stored.Labels = map[string]string{"external-label": "preserved"}
	stored.Spec.Selector = &metav1.LabelSelector{MatchLabels: map[string]string{batchv1.ControllerUidLabel: "job-uid"}}
	stored.Spec.Template.Labels[batchv1.ControllerUidLabel] = "job-uid"
	if err := reconciler.Update(ctx, stored); err != nil {
		t.Fatal(err)
	}
	if result := reconciler.createGeneratorJob(ctx, device); result.Err != nil || result.Action != steps.ActionStop {
		t.Fatalf("repeated application must succeed: %+v", result)
	}
	job := &batchv1.Job{}
	if err := reconciler.Get(ctx, client.ObjectKeyFromObject(device), job); err != nil {
		t.Fatal(err)
	}
	if job.ResourceVersion != stored.ResourceVersion || !reflect.DeepEqual(job.Spec, stored.Spec) {
		t.Fatal("repeated application must preserve existing Job spec and avoid an update")
	}
	if job.Labels["external-label"] != "preserved" || !metav1.IsControlledBy(job, device) {
		t.Fatal("repeated application must retain external labels and ownership")
	}
	device.Generation++
	if result := reconciler.createGeneratorJob(ctx, device); result.Err != nil || result.Action != steps.ActionStop {
		t.Fatalf("apply existing job: %+v", result)
	}
	if err := reconciler.Get(ctx, client.ObjectKeyFromObject(device), job); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(job.Spec, stored.Spec) || !reflect.DeepEqual(job.Annotations, stored.Annotations) {
		t.Fatal("existing Jobs must not be rewritten or relabeled as a newer generation")
	}

	stored.OwnerReferences[0].Name = "another-device"
	stored.OwnerReferences[0].UID = "another-device"
	if err := reconciler.Update(ctx, stored); err != nil {
		t.Fatal(err)
	}
	var ownerError *controllerutil.AlreadyOwnedError
	if result := reconciler.createGeneratorJob(ctx, device); result.Action != steps.ActionError || !errors.As(result.Err, &ownerError) {
		t.Fatalf("expected ownership conflict: %+v", result)
	}
}

func TestCreateGeneratorJobErrors(t *testing.T) {
	failure := errors.New("job API unavailable")
	for _, test := range []struct {
		name  string
		uid   types.UID
		funcs interceptor.Funcs
	}{
		{
			name: "build error",
		},
		{
			name: "read error",
			uid:  "device-1",
			funcs: interceptor.Funcs{Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
				return failure
			}},
		},
		{
			name: "create error",
			uid:  "device-1",
			funcs: interceptor.Funcs{Create: func(context.Context, client.WithWatch, client.Object, ...client.CreateOption) error {
				return failure
			}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			reconciler := newReconciler(t)
			reconciler.Client = fake.NewClientBuilder().WithScheme(reconciler.Scheme).WithInterceptorFuncs(test.funcs).Build()
			device := &chantico.MeasurementDevice{ObjectMeta: metav1.ObjectMeta{
				Name: TestMeasurementDeviceName, Namespace: ChanticoNamespace, UID: test.uid, Generation: 1,
			}}
			result := reconciler.createGeneratorJob(context.Background(), device)
			if result.Action != steps.ActionError || result.Err == nil {
				t.Fatalf("expected reconciliation error: %+v", result)
			}
			if test.uid != "" && !errors.Is(result.Err, failure) {
				t.Fatalf("must preserve API error: %v", result.Err)
			}
			if len(device.Status.Conditions) != 1 {
				t.Fatalf("expected generation failure condition: %+v", device.Status.Conditions)
			}
			condition := device.Status.Conditions[0]
			if condition.Type != string(chantico.ConditionGenerated) || condition.Status != metav1.ConditionFalse || condition.Reason != string(chantico.ReasonGenerationFailed) {
				t.Fatalf("unexpected failure condition: %+v", condition)
			}
		})
	}
}

func TestReconcileDeletion(t *testing.T) {
	now := metav1.Now()
	measurementDevice := &chantico.MeasurementDevice{
		ObjectMeta: metav1.ObjectMeta{
			Name:              TestMeasurementDeviceName,
			Namespace:         ChanticoNamespace,
			UID:               types.UID("dev-del"),
			DeletionTimestamp: &now,
			Finalizers:        []string{chantico.SNMPUpdateFinalizer},
		},
		Spec: chantico.MeasurementDeviceSpec{
			AuthFrom: &ch.SecretConfigMapSelector{Value: ""},
			Walks:    []string{"1.3.6.1"},
		},
	}

	// Owned job that must be deleted.
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "tno-generator",
			Namespace: ChanticoNamespace,
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: chantico.GroupVersion.String(),
					Kind:       "MeasurementDevice",
					Name:       measurementDevice.Name,
					UID:        measurementDevice.UID,
					Controller: ptr.To(true),
				},
			},
		},
	}

	exporter := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "chantico-snmp", Namespace: ChanticoNamespace},
	}
	// Fragment of the device and of another device.
	fragment := snmpFragment(measurementDevice.Name, ChanticoNamespace, "auths: {gone: {version: 3}}\n")
	fragment.Labels[md.MeasurementDeviceUIDLabel] = string(measurementDevice.UID)
	fragment.OwnerReferences = job.OwnerReferences
	other := snmpFragment("other", ChanticoNamespace, "auths: {kept: {version: 3}}\n")
	r := newReconciler(t, measurementDevice, job, exporter, fragment, other)

	// Start deletion of measurementDevice.
	res := r.reconcileDeletion(context.Background(), measurementDevice)
	if res.Action == steps.ActionError {
		t.Fatalf("reconcileDeletion errored: %v", res.Err)
	}
	if res.Action != steps.ActionStop {
		t.Fatalf("expected Stop, got %v", res.Action)
	}
	if !controllerutil.ContainsFinalizer(measurementDevice, chantico.SNMPUpdateFinalizer) {
		t.Fatal("finalizer must remain until job deletion completes")
	}
	if res = r.reconcileDeletion(context.Background(), measurementDevice); res.Action == steps.ActionError {
		t.Fatalf("finish deletion: %v", res.Err)
	}

	// Fragment must be removed and left out of the merged config.
	err := r.Get(context.Background(), client.ObjectKeyFromObject(fragment), &corev1.Secret{})
	if !apierrors.IsNotFound(err) {
		t.Fatalf("expected fragment to be deleted, got err=%v", err)
	}
	merged := &corev1.Secret{}
	if err := r.Get(context.Background(), types.NamespacedName{Name: md.MergedSecretName, Namespace: ChanticoNamespace}, merged); err != nil {
		t.Fatalf("expected merged Secret: %v", err)
	}
	if got := string(merged.Data[md.SnmpConfigKey]); strings.Contains(got, "gone") || !strings.Contains(got, "kept") {
		t.Fatalf("unexpected merged config after deletion:\n%s", got)
	}

	// Owned job must be deleted.
	got := &batchv1.Job{}
	err = r.Get(context.Background(),
		types.NamespacedName{Name: job.Name, Namespace: job.Namespace}, got)
	if !apierrors.IsNotFound(err) {
		t.Fatalf("expected owned job to be deleted, got err=%v", err)
	}

	// Finalizer must have been removed.
	if controllerutil.ContainsFinalizer(measurementDevice, chantico.SNMPUpdateFinalizer) {
		t.Fatalf("expected finalizer %q to be removed", chantico.SNMPUpdateFinalizer)
	}
}
