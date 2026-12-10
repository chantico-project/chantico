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
	"fmt"
	"strconv"

	chantico "chantico/api/v1alpha1"

	"go.yaml.in/yaml/v2"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"

	config "chantico/internal/configuration"
	"chantico/internal/k8s"
	md "chantico/internal/measurementdevice"
	"chantico/internal/snmp"
	"chantico/internal/steps"

	appsv1 "k8s.io/api/apps/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrlcontroller "sigs.k8s.io/controller-runtime/pkg/controller"
	util "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	log "sigs.k8s.io/controller-runtime/pkg/log"
)

// +kubebuilder:rbac:groups=chantico-project.github.io,resources=measurementdevices,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=chantico-project.github.io,resources=measurementdevices/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=chantico-project.github.io,resources=measurementdevices/finalizers,verbs=create;update;patch
// +kubebuilder:rbac:groups=batch,resources=jobs,verbs=get;list;watch;create;patch;update;delete
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;update;patch

// MeasurementDeviceReconciler reconciles a MeasurementDevice
type MeasurementDeviceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Jobs   md.GeneratorJobBuilder
}

// EnsureMergedSNMPConfig creates the merged SNMP Secret if it does not exist.
func EnsureMergedSNMPConfig(ctx context.Context, reader client.Reader, writer client.Writer, namespace string) error {
	key := client.ObjectKey{Name: md.MergedSecretName, Namespace: namespace}
	secret := &corev1.Secret{}
	if err := reader.Get(ctx, key, secret); err == nil {
		return nil
	} else if !apierrors.IsNotFound(err) {
		return fmt.Errorf("get merged SNMP Secret %s: %w", key, err)
	}

	emptyConfig, err := snmp.MergeSortedSNMPConfigs(nil)
	if err != nil {
		return fmt.Errorf("build initial merged SNMP config: %w", err)
	}
	secret = &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      key.Name,
			Namespace: key.Namespace,
			Labels:    map[string]string{k8s.TypeLabelKey: k8s.TypeValueMergedSNMP},
		},
		Data: map[string][]byte{md.SnmpConfigKey: emptyConfig},
	}
	if err := writer.Create(ctx, secret); err != nil && !apierrors.IsAlreadyExists(err) {
		return fmt.Errorf("create merged SNMP Secret %s: %w", key, err)
	}
	return nil
}

func (r *MeasurementDeviceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&chantico.MeasurementDevice{}).
		Owns(&batchv1.Job{}).
		Owns(&corev1.Secret{}).
		WithOptions(ctrlcontroller.Options{MaxConcurrentReconciles: 1}). // Race conditions might occur when multiple generator jobs run simultaneously, so only allow one at a time.
		WithLogConstructor(controllerLogConstructor(mgr, "MeasurementDeviceController")).
		Complete(r)
}

func (r *MeasurementDeviceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (_ ctrl.Result, reterr error) {
	l := log.FromContext(ctx)

	measurementDevice := &chantico.MeasurementDevice{}
	err := r.Get(ctx, req.NamespacedName, measurementDevice)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}
	l = l.WithValues("generation", measurementDevice.GetGeneration())
	ctx = log.IntoContext(ctx, l)

	patchStatus, err := newStatusPatcher(ctx, r.Client, measurementDevice)
	if err != nil {
		return ctrl.Result{}, err
	}
	defer patchStatus(&reterr)

	measurementDevice.UpdateStatusCondition(chantico.ConditionReady, metav1.ConditionUnknown, chantico.ReasonReconciling, "Reconciliation is in progress")
	return steps.Run(ctx, measurementDevice,
		r.reconcileDeletion,
		r.ensureFinalizerIsSet,
		r.reconcileGeneratorSecret,
		r.reconcileSNMPGeneratorJob,
		r.adoptSNMPFragment,
		r.reconcileMergedSNMPFile,
		r.reconcileExporterReload,
		r.reconcileReady,
	)
}

func (r *MeasurementDeviceReconciler) reconcileDeletion(ctx context.Context, measurementDevice *chantico.MeasurementDevice) steps.StepResult {
	if measurementDevice.GetDeletionTimestamp() == nil {
		return steps.Continue()
	}

	if !util.ContainsFinalizer(measurementDevice, chantico.SNMPUpdateFinalizer) {
		return steps.Stop()
	}

	log.FromContext(ctx).Info("Deleting MeasurementDevice SNMP configuration", "MeasurementDevice", measurementDevice.Name)
	jobs, err := r.getOwnedJobs(ctx, measurementDevice)
	if err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionFalse, chantico.ReasonCleanupFailed, "Failed to get owned jobs: "+err.Error())
		return steps.Error(err)
	}
	for i := range jobs {
		job := &jobs[i]
		if err := r.Delete(ctx, job, client.PropagationPolicy(metav1.DeletePropagationForeground)); client.IgnoreNotFound(err) != nil {
			measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionFalse, chantico.ReasonCleanupFailed, "Failed to delete owned job: "+err.Error())
			return steps.Error(err)
		}
	}
	if len(jobs) > 0 {
		return steps.Stop()
	}
	fragment := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{
		Name:      md.SnmpFragmentSecretName(measurementDevice.GetName()),
		Namespace: measurementDevice.GetNamespace(),
	}}
	if err := r.Delete(ctx, fragment); client.IgnoreNotFound(err) != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionFalse, chantico.ReasonCleanupFailed, "Error while removing SNMP fragment Secret: "+err.Error())
		return steps.Error(err)
	}

	if res := r.reconcileMergedSNMPFile(ctx, measurementDevice); res.Action == steps.ActionError {
		return res
	}
	if res := r.reconcileExporterReload(ctx, measurementDevice); res.Action == steps.ActionError {
		return res
	}

	util.RemoveFinalizer(measurementDevice, chantico.SNMPUpdateFinalizer)
	return steps.Stop()
}

func (r *MeasurementDeviceReconciler) ensureFinalizerIsSet(ctx context.Context, measurementDevice *chantico.MeasurementDevice) steps.StepResult {
	if util.ContainsFinalizer(measurementDevice, chantico.SNMPUpdateFinalizer) {
		return steps.Continue()
	}
	util.AddFinalizer(measurementDevice, chantico.SNMPUpdateFinalizer)
	return steps.Stop()
}

func (r *MeasurementDeviceReconciler) reconcileGeneratorSecret(ctx context.Context, measurementDevice *chantico.MeasurementDevice) steps.StepResult {
	desired, err := r.desiredGeneratorConfig(ctx, measurementDevice)
	if err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionGenerated, metav1.ConditionFalse, chantico.ReasonGenerationFailed, "Failed to build generator config: "+err.Error())
		return steps.Error(err)
	}

	configMap := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      md.GeneratorSecretName(measurementDevice.GetName()),
			Namespace: measurementDevice.GetNamespace(),
			Labels: map[string]string{
				k8s.TypeLabelKey:             k8s.TypeValueGenerator,
				md.MeasurementDeviceUIDLabel: string(measurementDevice.GetUID()),
			},
		},
		Data: map[string][]byte{md.GeneratorConfigKey: []byte(desired)},
	}

	err = k8s.ApplyWithOwner(ctx, r.Client, r.Scheme, measurementDevice, configMap, func(existing, desired *corev1.Secret) {
		existing.Data = desired.Data
	})
	if err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionGenerated, metav1.ConditionFalse, chantico.ReasonGenerationFailed, "Failed to apply generator Secret "+configMap.Name+": "+err.Error())
		return steps.Error(err)
	}

	log.FromContext(ctx).Info("Generator Secret has been applied successfully.", "secret", configMap.Name)
	measurementDevice.UpdateStatusCondition(chantico.ConditionGenerated, metav1.ConditionTrue, chantico.ReasonReconciled, "Generator Secret has been applied successfully")
	return steps.Continue()
}

func (r *MeasurementDeviceReconciler) desiredGeneratorConfig(ctx context.Context, measurementDevice *chantico.MeasurementDevice) ([]byte, error) {
	authString, err := measurementDevice.Spec.AuthFrom.Resolve(ctx, r.Client, measurementDevice.Namespace)
	if err != nil {
		return []byte{}, err
	}

	var ga snmp.GeneratorAuth

	err = yaml.Unmarshal([]byte(authString), &ga)
	if err != nil {
		return []byte{}, err
	}
	return yaml.Marshal(
		snmp.GeneratorConfig{
			Auths:   map[string]*snmp.GeneratorAuth{measurementDevice.Name: &ga},
			Modules: map[string]*snmp.GeneratorModule{measurementDevice.Name: {Walk: measurementDevice.Spec.Walks}},
		},
	)
}

func (r *MeasurementDeviceReconciler) reconcileSNMPGeneratorJob(ctx context.Context, measurementDevice *chantico.MeasurementDevice) steps.StepResult {
	jobs, err := r.getOwnedJobs(ctx, measurementDevice)
	if err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionGenerated, metav1.ConditionFalse, chantico.ReasonGenerationFailed, "Failed to get owned SNMP Generator jobs: "+err.Error())
		return steps.Error(err)
	}

	switch len(jobs) {
	case 0:
		return r.createGeneratorJob(ctx, measurementDevice)
	case 1:
		return r.evaluateGeneratorJob(ctx, measurementDevice, &jobs[0])
	default:
		measurementDevice.UpdateStatusCondition(chantico.ConditionGenerated, metav1.ConditionFalse, chantico.ReasonGenerationFailed, "Expected at most 1 owned job, found "+strconv.Itoa(len(jobs)))
		return steps.Error(fmt.Errorf("expected at most 1 owned job, found %d", len(jobs)))
	}
}

func (r *MeasurementDeviceReconciler) createGeneratorJob(
	ctx context.Context, measurementDevice *chantico.MeasurementDevice,
) steps.StepResult {
	desired, err := r.Jobs.BuildJob(measurementDevice)
	if err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionGenerated, metav1.ConditionFalse, chantico.ReasonGenerationFailed, "Failed to build SNMP Generator job: "+err.Error())
		return steps.Error(err)
	}

	job := desired.DeepCopy()
	result, err := util.CreateOrUpdate(ctx, r.Client, job, func() error {
		if job.ResourceVersion == "" {
			job.Spec = desired.Spec
		}
		return util.SetControllerReference(measurementDevice, job, r.Scheme)
	})
	if err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionGenerated, metav1.ConditionFalse, chantico.ReasonGenerationFailed, "Failed to apply SNMP Generator job: "+err.Error())
		return steps.Error(err)
	}

	log.FromContext(ctx).Info("Applied SNMP Generator job", "job", job.Name, "result", result)
	measurementDevice.UpdateStatusCondition(chantico.ConditionGenerated, metav1.ConditionUnknown, chantico.ReasonGenerationPending, "SNMP Generator Job applied")
	return steps.Stop()
}

func (r *MeasurementDeviceReconciler) evaluateGeneratorJob(ctx context.Context, measurementDevice *chantico.MeasurementDevice, job *batchv1.Job) steps.StepResult {
	l := log.FromContext(ctx)

	if jobGeneration(job) != measurementDevice.GetGeneration() {
		l.Info("Stale SNMP Generator job, deleting...", "job", job.Name)
		if err := r.Delete(ctx, job, client.PropagationPolicy(metav1.DeletePropagationForeground)); client.IgnoreNotFound(err) != nil {
			measurementDevice.UpdateStatusCondition(chantico.ConditionGenerated, metav1.ConditionFalse, chantico.ReasonGenerationFailed, "Failed to delete stale SNMP Generator job "+job.Name+": "+err.Error())
			return steps.Error(err)
		}
		return steps.Stop()
	}

	switch {
	case isJobSuccessful(job):
		l.Info("Generator job succeeded", "job", job.Name)
		measurementDevice.UpdateStatusCondition(chantico.ConditionGenerated, metav1.ConditionUnknown, chantico.ReasonGenerationPending, "SNMP Generator Job succeeded; generated config is being verified")
		return steps.Continue()
	case isJobFailed(job):
		l.Info("Generator job failed", "job", job.Name)
		measurementDevice.UpdateStatusCondition(chantico.ConditionGenerated, metav1.ConditionFalse, chantico.ReasonGenerationFailed, "SNMP Generator Job failed")
		return steps.Stop()
	default:
		l.Info("Generator job is running", "job", job.Name)
		measurementDevice.UpdateStatusCondition(chantico.ConditionGenerated, metav1.ConditionUnknown, chantico.ReasonGenerationPending, "SNMP Generator Job is running")
		return steps.Stop()
	}
}

// isFragmentOf reports whether the SNMP fragment was written for the given device. The UID label
// is set by the generator Job and is what ties a fragment to its device, whether or not the
// fragment has been adopted yet.
func isFragmentOf(fragment *corev1.Secret, device *chantico.MeasurementDevice) bool {
	return device.GetUID() != "" && fragment.Labels[md.MeasurementDeviceUIDLabel] == string(device.GetUID())
}

// adoptSNMPFragment makes the device the controller of the fragment its generator Job wrote, so
// Kubernetes garbage collection removes it together with the device. Only fragments carrying the
// device's UID label are adopted.
func (r *MeasurementDeviceReconciler) adoptSNMPFragment(ctx context.Context, measurementDevice *chantico.MeasurementDevice) steps.StepResult {
	key := client.ObjectKey{Name: md.SnmpFragmentSecretName(measurementDevice.GetName()), Namespace: measurementDevice.GetNamespace()}
	fragment := &corev1.Secret{}
	if err := r.Get(ctx, key, fragment); err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionFalse, chantico.ReasonApplyFailed, "Failed to read SNMP fragment Secret "+key.Name+": "+err.Error())
		return steps.Error(err)
	}

	if !isFragmentOf(fragment, measurementDevice) {
		err := fmt.Errorf("SNMP fragment %s does not carry the UID of measurement device %s", key.Name, measurementDevice.GetUID())
		measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionFalse, chantico.ReasonApplyFailed, err.Error())
		return steps.Error(err)
	}
	if metav1.IsControlledBy(fragment, measurementDevice) {
		return steps.Continue()
	}

	patch := client.MergeFrom(fragment.DeepCopy())
	if err := util.SetControllerReference(measurementDevice, fragment, r.Scheme); err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionFalse, chantico.ReasonApplyFailed, "Failed to adopt SNMP fragment Secret "+key.Name+": "+err.Error())
		return steps.Error(err)
	}
	if err := r.Patch(ctx, fragment, patch); err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionFalse, chantico.ReasonApplyFailed, "Failed to patch SNMP fragment Secret "+key.Name+": "+err.Error())
		return steps.Error(err)
	}
	log.FromContext(ctx).Info("Adopted SNMP fragment", "secret", key.Name)
	return steps.Continue()
}

// deleteSNMPFragment removes the fragment of the device. A Secret that does not carry the device's
// UID label is left alone.
func (r *MeasurementDeviceReconciler) deleteSNMPFragment(ctx context.Context, measurementDevice *chantico.MeasurementDevice) error {
	fragment := &corev1.Secret{}
	key := client.ObjectKey{Name: md.SnmpFragmentSecretName(measurementDevice.GetName()), Namespace: measurementDevice.GetNamespace()}
	if err := r.Get(ctx, key, fragment); err != nil {
		return client.IgnoreNotFound(err)
	}
	if !isFragmentOf(fragment, measurementDevice) {
		return nil
	}
	return client.IgnoreNotFound(r.Delete(ctx, fragment))
}

// mergedSNMPConfig merges the SNMP fragments of all devices. When the given device is being
// deleted its fragment is left out, whether or not it has been removed from the cache yet.
func (r *MeasurementDeviceReconciler) mergedSNMPConfig(ctx context.Context, measurementDevice *chantico.MeasurementDevice) ([]byte, error) {
	fragments := &corev1.SecretList{}
	if err := r.List(ctx, fragments, client.MatchingLabels{k8s.TypeLabelKey: k8s.TypeValueSNMPFragment}); err != nil {
		return nil, err
	}

	configs := map[string][]byte{}
	for i := range fragments.Items {
		fragment := &fragments.Items[i]
		if fragment.GetDeletionTimestamp() != nil {
			continue
		}
		if measurementDevice.GetDeletionTimestamp() != nil && isFragmentOf(fragment, measurementDevice) {
			continue
		}
		configs[fragment.Namespace+"/"+fragment.Name] = []byte(fragment.Data[md.SnmpConfigKey])
	}
	return snmp.MergeSortedSNMPConfigs(configs)
}

func (r *MeasurementDeviceReconciler) reconcileMergedSNMPFile(ctx context.Context, measurementDevice *chantico.MeasurementDevice) steps.StepResult {
	merged, err := r.mergedSNMPConfig(ctx, measurementDevice)
	if err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionFalse, chantico.ReasonApplyFailed, "Failed to read SNMP configs: "+err.Error())
		return steps.Error(err)
	}

	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{
		Name:      md.MergedSecretName,
		Namespace: config.ValidatedEnv.PodNamespace,
	}}
	result, err := util.CreateOrUpdate(ctx, r.Client, secret, func() error {
		if secret.Labels == nil {
			secret.Labels = map[string]string{}
		}
		secret.Labels[k8s.TypeLabelKey] = k8s.TypeValueMergedSNMP
		secret.Data = map[string][]byte{md.SnmpConfigKey: merged}
		return nil
	})
	if err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionFalse, chantico.ReasonApplyFailed, "Failed to apply merged SNMP Secret "+secret.Name+": "+err.Error())
		return steps.Error(err)
	}

	if result == util.OperationResultNone {
		measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionUnknown, chantico.ReasonReconciling, "Merged SNMP Secret is up to date; exporter reload is being verified")
		return steps.Continue()
	}

	measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionUnknown, chantico.ReasonReconciling, "Merged SNMP Secret has been applied successfully; exporter reload is pending")
	return steps.Continue()
}

func (r *MeasurementDeviceReconciler) reconcileExporterReload(ctx context.Context, measurementDevice *chantico.MeasurementDevice) steps.StepResult {
	merged, err := r.mergedSNMPConfig(ctx, measurementDevice)
	if err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionFalse, chantico.ReasonApplyFailed, "Failed to read SNMP configs: "+err.Error())
		return steps.Error(err)
	}

	desiredHash := snmp.Hash(merged)

	exporter, err := r.getSnmpExporterDeployment(ctx)
	if err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionFalse, chantico.ReasonDependencyUnavailable, "Failed to get SNMP exporter deployment: "+err.Error())
		return steps.Error(err)
	}

	current := exporter.Spec.Template.Annotations[md.ConfigHashAnnotation]
	if current == desiredHash {
		measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionTrue, chantico.ReasonReconciled, "SNMP exporter is up to date with merged config.")
		return steps.Continue()
	}

	patch := client.MergeFrom(exporter.DeepCopy())
	if exporter.Spec.Template.Annotations == nil {
		exporter.Spec.Template.Annotations = map[string]string{}
	}
	exporter.Spec.Template.Annotations[md.ConfigHashAnnotation] = desiredHash
	if err := r.Patch(ctx, exporter, patch); err != nil {
		measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionFalse, chantico.ReasonApplyFailed, "Failed to patch SNMP exporter deployment "+exporter.Name+": "+err.Error())
		return steps.Error(err)
	}

	log.FromContext(ctx).Info("Triggered SNMP exporter reload", "hash", desiredHash)
	measurementDevice.UpdateStatusCondition(chantico.ConditionApplied, metav1.ConditionTrue, chantico.ReasonReconciled, "SNMP exporter deployment annotation updated to trigger reload")
	return steps.Continue()
}

func (r *MeasurementDeviceReconciler) reconcileReady(ctx context.Context, measurementDevice *chantico.MeasurementDevice) steps.StepResult {
	measurementDevice.UpdateStatusCondition(chantico.ConditionReady, metav1.ConditionTrue, chantico.ReasonReconciled, "Fully reconciled and ready")
	return steps.Continue()
}

func (r *MeasurementDeviceReconciler) getSnmpExporterDeployment(ctx context.Context) (*appsv1.Deployment, error) {
	var deploy appsv1.Deployment
	if err := r.Get(ctx, client.ObjectKey{Name: "chantico-snmp", Namespace: config.ValidatedEnv.PodNamespace}, &deploy); err != nil {
		return nil, err
	}
	return &deploy, nil
}

func jobGeneration(job *batchv1.Job) int64 {
	s := job.GetAnnotations()[md.GenerationAnnotation]
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

func isJobFailed(job *batchv1.Job) bool {
	for _, condition := range job.Status.Conditions {
		if condition.Type == batchv1.JobFailed && condition.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

func isJobSuccessful(job *batchv1.Job) bool {
	for _, condition := range job.Status.Conditions {
		if condition.Type == batchv1.JobComplete && condition.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

func (r *MeasurementDeviceReconciler) getOwnedJobs(ctx context.Context, measurementDevice *chantico.MeasurementDevice) ([]batchv1.Job, error) {
	jobList := &batchv1.JobList{}
	if err := r.List(ctx, jobList, client.InNamespace(measurementDevice.GetNamespace())); err != nil {
		return nil, err
	}

	var ownedJobs []batchv1.Job
	for _, job := range jobList.Items {
		for _, ownerRef := range job.OwnerReferences {
			if ownerRef.UID == measurementDevice.GetUID() {
				ownedJobs = append(ownedJobs, job)
			}
		}
	}
	return ownedJobs, nil
}
