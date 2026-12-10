package measurementdevice

import (
	"strconv"
	"strings"
	"testing"

	chantico "chantico/api/v1alpha1"
	config "chantico/internal/configuration"
	img "chantico/internal/images"
	vol "chantico/internal/volumes"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

func TestBuildGeneratorJob(t *testing.T) {
	previousEnv := config.ValidatedEnv
	config.ValidatedEnv.VolumeClaim = "chantico-volume-claim"
	t.Cleanup(func() { config.ValidatedEnv = previousEnv })

	dev := &chantico.MeasurementDevice{
		ObjectMeta: metav1.ObjectMeta{
			Name:       "tno",
			Namespace:  "chantico",
			UID:        types.UID("a-random-uid"),
			Generation: 7,
		},
	}

	var builder GeneratorJobBuilder = SNMPGeneratorJobBuilder{}
	job, err := builder.BuildJob(dev)
	if err != nil {
		t.Fatalf("BuildGeneratorJob: %v", err)
	}
	if len(job.OwnerReferences) != 0 || job.ResourceVersion != "" {
		t.Fatal("builder must leave application and ownership to the controller")
	}
	if job.Name != "tno" || job.Namespace != "chantico" {
		t.Errorf("unexpected name/ns: %s/%s", job.Name, job.Namespace)
	}
	if len(job.Labels) != 0 {
		t.Errorf("builder must not add Job labels: %v", job.Labels)
	}
	if gen := job.Annotations[GenerationAnnotation]; gen != strconv.FormatInt(7, 10) {
		t.Errorf("missing/wrong generation annotation: %q", gen)
	}
	if got := *job.Spec.BackoffLimit; got != 3 {
		t.Errorf("BackoffLimit = %d, want 3", got)
	}

	pod := job.Spec.Template.Spec
	if pod.ServiceAccountName != "snmp-uploader" {
		t.Errorf("ServiceAccountName = %q, want snmp-uploader", pod.ServiceAccountName)
	}
	if pod.AutomountServiceAccountToken == nil || !*pod.AutomountServiceAccountToken {
		t.Error("the uploader needs the service account token")
	}
	if pod.SecurityContext == nil || pod.SecurityContext.FSGroup == nil {
		t.Fatal("emptyDir shared between containers needs group write access for the non-root generator")
	}

	// The generator writes to the pod-local shared volume, not to the data volume.
	if len(pod.InitContainers) != 1 || pod.InitContainers[0].Image != img.SnmpGenerator {
		t.Fatalf("expected one upstream generator init container, got %+v", pod.InitContainers)
	}
	generator := pod.InitContainers[0]
	joinedArgs := strings.Join(generator.Args, " ")
	for _, want := range []string{
		"--output-path /data/shared/" + SnmpConfigKey,
		"--generator-path /data/snmp/generators/" + GeneratorConfigKey,
		"--mibs-dir /data/snmp/mibs",
	} {
		if !strings.Contains(joinedArgs, want) {
			t.Errorf("generator args %q missing %q", joinedArgs, want)
		}
	}
	if strings.Contains(joinedArgs, "/data/snmp/output") {
		t.Errorf("generator must not write to the data volume output directory: %q", joinedArgs)
	}

	// Only the MIBs are read from the data volume.
	for _, m := range generator.VolumeMounts {
		if m.Name == vol.ChanticoVolumeMount && (m.MountPath != "/data/snmp/mibs" || !m.ReadOnly) {
			t.Errorf("unexpected data volume mount %+v", m)
		}
	}

	if len(pod.Containers) != 1 || pod.Containers[0].Name != "snmp-uploader" {
		t.Fatalf("expected one uploader container, got %+v", pod.Containers)
	}
	uploader := pod.Containers[0]
	if !strings.Contains(strings.Join(uploader.Command, " "), "kubectl apply --server-side") {
		t.Errorf("uploader command does not apply the fragment: %q", uploader.Command)
	}
	if !strings.Contains(strings.Join(uploader.Command, " "), MeasurementDeviceUIDLabel+"=a-random-uid") {
		t.Errorf("uploader command does not label the fragment with the device UID: %q", uploader.Command)
	}

	// Volumes: shared emptyDir, data volume claim, generator Secret.
	if len(pod.Volumes) != 3 {
		t.Fatalf("expected 3 volumes, got %+v", pod.Volumes)
	}
	if pod.Volumes[0].EmptyDir == nil {
		t.Errorf("first volume must be the shared emptyDir: %+v", pod.Volumes[0])
	}
	if pod.Volumes[1].PersistentVolumeClaim == nil || pod.Volumes[1].PersistentVolumeClaim.ClaimName != "chantico-volume-claim" {
		t.Errorf("second volume must be the data volume claim: %+v", pod.Volumes[1])
	}
	if pod.Volumes[2].Secret == nil || pod.Volumes[2].Secret.SecretName != "chantico-snmp-generator-tno" {
		t.Errorf("third volume must be the generator Secret: %+v", pod.Volumes[2])
	}
	if got := job.Spec.Template.Labels[vol.DataVolumeLabel]; got != "chantico-volume-claim" {
		t.Errorf("pod label %q = %q, want chantico-volume-claim", vol.DataVolumeLabel, got)
	}
}

func TestSnmpFragmentNameMatchesUploader(t *testing.T) {
	dev := &chantico.MeasurementDevice{ObjectMeta: metav1.ObjectMeta{Name: "tno", Namespace: "chantico", UID: "a-random-uid"}}
	job, err := SNMPGeneratorJobBuilder{}.BuildJob(dev)
	if err != nil {
		t.Fatal(err)
	}
	command := strings.Join(job.Spec.Template.Spec.Containers[0].Command, " ")
	if !strings.Contains(command, "kubectl create secret generic "+SnmpFragmentSecretName("tno")+" ") {
		t.Errorf("uploader does not create the fragment %q: %s", SnmpFragmentSecretName("tno"), command)
	}
}
