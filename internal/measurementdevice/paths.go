package measurementdevice

import (
	"fmt"
)

const (
	GenerationAnnotation = "chantico-project.github.io/generation"
	ConfigHashAnnotation = "chantico-project.github.io/config-hash"
	// MeasurementDeviceUIDLabel holds the UID of the MeasurementDevice that wrote a fragment.
	// It is used to verify ownership before a fragment is adopted or deleted.
	MeasurementDeviceUIDLabel = "chantico-project.github.io/measurement-device-uid"
)

// Subdirectories under the chantico data volume.
const (
	GeneratorSubDir = "snmp/generators/"
	MibsSubDir      = "snmp/mibs/"
)

// Secret names and keys. The merged Secret lives in the namespace of the controller.
const (
	GeneratorTemplate    = "chantico-snmp-generator-%s"
	SnmpFragmentTemplate = "chantico-snmp-fragment-%s"

	MergedSecretName = "chantico-snmp-config"

	GeneratorConfigKey = "generator.yml"
	SnmpConfigKey      = "snmp.yml"
)

func GeneratorSecretName(deviceName string) string {
	return fmt.Sprintf(GeneratorTemplate, deviceName)
}
func SnmpFragmentSecretName(deviceName string) string {
	return fmt.Sprintf(SnmpFragmentTemplate, deviceName)
}
