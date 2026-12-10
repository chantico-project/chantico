package measurementdevice

import (
	chantico "chantico/api/v1alpha1"

	batchv1 "k8s.io/api/batch/v1"

	"chantico/internal/filestore"
	img "chantico/internal/images"
	"chantico/internal/k8s"
	vol "chantico/internal/volumes"
	"fmt"
	"os"
	"path"
	"strconv"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

// GeneratorJobBuilder constructs the desired SNMP generator Job without applying it.
type GeneratorJobBuilder interface {
	BuildJob(device *chantico.MeasurementDevice) (*batchv1.Job, error)
}

// SNMPGeneratorJobBuilder builds generator Jobs that use the shared volume.
type SNMPGeneratorJobBuilder struct{}

// BuildJob returns the desired Job for a measurement device.
func (SNMPGeneratorJobBuilder) BuildJob(device *chantico.MeasurementDevice) (*batchv1.Job, error) {
	return BuildGeneratorJob(device)
}

// BuildGeneratorJob builds a Job that writes SNMP configuration to the shared volume.
func BuildGeneratorJob(measurementDevice *chantico.MeasurementDevice) (*batchv1.Job, error) {
	if measurementDevice.UID == "" {
		return nil, fmt.Errorf("measurement device UID is required for generator output")
	}
	volume, err := vol.GetChanticoVolume() // ugly?
	if err != nil {
		return nil, err
	}

	const podMountPath = "/data"
	const generatorVolumeName = "generator-config"
	fs := filestore.VolumeFileStore{Root: podMountPath}

	serviceAccountName := "snmp-uploader"
	generatorDir := fs.Resolve(GeneratorSubDir)
	generatorPath := path.Join(generatorDir, GeneratorConfigKey)
	mibsDir := fs.Resolve(MibsSubDir)
	sharedDir := fs.Resolve("shared")
	sharedVolumeName := "sharedvolume"
	outputFile := path.Join(sharedDir, SnmpConfigKey)
	claim := volume.PersistentVolumeClaim.ClaimName
	backoffLimit := int32(3)
	uid := int64(os.Getuid())
	gid := int64(os.Getgid())
	runAsNonRoot := uid != 0

	fragmentName := SnmpFragmentSecretName(measurementDevice.GetName())

	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      measurementDevice.GetName(),
			Namespace: measurementDevice.GetNamespace(),
			Annotations: map[string]string{
				GenerationAnnotation: strconv.FormatInt(measurementDevice.GetGeneration(), 10),
			},
		},
		Spec: batchv1.JobSpec{
			BackoffLimit: &backoffLimit,
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{vol.DataVolumeLabel: claim},
				},
				Spec: corev1.PodSpec{
					AutomountServiceAccountToken: ptr.To(true),
					Affinity:                     vol.DataVolumeAffinity(claim),
					SecurityContext: &corev1.PodSecurityContext{
						RunAsNonRoot: &runAsNonRoot,
						RunAsUser:    &uid,
						RunAsGroup:   &gid,
						FSGroup:      &gid,
						SeccompProfile: &corev1.SeccompProfile{
							Type: corev1.SeccompProfileTypeRuntimeDefault,
						},
					},
					ServiceAccountName: serviceAccountName,
					InitContainers: []corev1.Container{
						{
							Name:  "snmp-generator",
							Image: img.SnmpGenerator,
							// The umask keeps the generated output, which holds credentials, private to the job user.
							Command: []string{
								"/bin/sh", "-c", `umask 077 && exec /bin/generator "$@"`, "generator",
							},
							Args: []string{
								"generate",
								"--output-path", outputFile,
								"--generator-path", generatorPath,
								"--mibs-dir", mibsDir,
							},
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      vol.ChanticoVolumeMount,
									MountPath: mibsDir,
									SubPath:   path.Clean(MibsSubDir),
									ReadOnly:  true,
								},
								{
									Name:      generatorVolumeName,
									MountPath: generatorDir,
									ReadOnly:  true,
								},
								{
									Name:      sharedVolumeName,
									MountPath: sharedDir,
								},
							},
						},
					},
					Containers: []corev1.Container{
						{
							Name:  "snmp-uploader",
							Image: "bitnami/kubectl:latest",
							Command: []string{
								// `--server-side` means that the job doesn't need read access to secrets
								"/bin/sh", "-c", fmt.Sprintf(
									"kubectl create secret generic %s --from-file=%s --dry-run=client -o yaml | kubectl label --local -f - %s=%s %s=%s -o yaml | kubectl apply --server-side -f -",
									fragmentName,
									outputFile,
									k8s.TypeLabelKey,
									k8s.TypeValueSNMPFragment,
									MeasurementDeviceUIDLabel,
									measurementDevice.GetUID(),
								),
							},
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      sharedVolumeName,
									MountPath: sharedDir,
								},
							},
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: sharedVolumeName,
							VolumeSource: corev1.VolumeSource{
								EmptyDir: &corev1.EmptyDirVolumeSource{},
							},
						},
						volume,
						{
							Name: generatorVolumeName,
							VolumeSource: corev1.VolumeSource{
								Secret: &corev1.SecretVolumeSource{
									SecretName: GeneratorSecretName(measurementDevice.GetName()),
								},
							},
						},
					},
					RestartPolicy: corev1.RestartPolicyNever,
				},
			},
		},
	}

	return job, nil
}
