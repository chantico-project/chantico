

---
title: "System architecture"
weight: 18
main:
  parent: technical
---

The system overview shows the main components of Chantico, while the SNMP lifecycle below explains how a generated configuration reaches the exporter.

## System overview

Start with the three custom resources above the controller and follow the flow downward. 
Solid arrows show configuration or metric flow and dashed arrows show reconciliation triggers or lifecycle actions.
Blue highlights the controller.

```kroki {_type=d2 _output=embed}
direction: down

classes: {
  resource: {
    style: {
      fill: "#ffffff"
      stroke: "#94a3b8"
      font-color: "#263238"
      font-size: 20
    }
  }
  config: {
    shape: page
  }
  action: {
    style: {
      stroke: "#64748b"
      stroke-dash: 4
    }
  }
}

measurement_device: "MeasurementDevice\n<crd>" { class: resource }
physical_measurement: "PhysicalMeasurement\n<crd>" { class: resource }
datacenter_resource: "DataCenterResource\n<crd>" { class: resource }
templates: "PromQL Templates\n<cm>" { class: [resource; config] }
controller: "Chantico Controller\n<pod>" {
  class: resource
  style: {
    fill: "#e8f0fb"
    stroke: "#326CE5"
    font-color: "#263238"
    bold: true
  }
}
snmp: "" {
  grid-columns: 2
  horizontal-gap: 100
  style.fill: transparent
  style.stroke: transparent

  file_browser: "File Browser\n<pod>" { class: resource }
  mibs: "MIBs volume\n<pvc>" { class: resource }
  configuration: "SNMP config Secret" { class: resource }
  exporter: "SNMP Exporter\n<pod>" { class: resource }
}
prometheus: "Prometheus\n<pod>" { class: resource }
victoria_metrics: "VictoriaMetrics\n<pod>" { class: resource }

measurement_device -> controller: "Reconciles" { class: action }
physical_measurement -> controller: "Reconciles" { class: action }
datacenter_resource -> controller: "Reconciles" { class: action }
templates -> controller: "Reads"
controller -> snmp: { style.opacity: 0 }
controller -> snmp.configuration: "Writes merged config" { class: action }
snmp.file_browser -> snmp.mibs: "Manages MIBs"
snmp.configuration -> snmp.exporter: "Reads config"
snmp.mibs -> snmp.exporter: "Reads MIBs"
snmp.exporter -> prometheus: "Scraped metrics"
snmp -> prometheus: { style.opacity: 0 }
controller -> prometheus: "Targets / rules"
prometheus -> victoria_metrics: "Remote write"
```

The three custom resources drive different parts of the configuration:

| Resource | Controller output |
| --- | --- |
| `MeasurementDevice` | SNMP generator input, Job, and exporter configuration |
| `PhysicalMeasurement` | `ScrapeConfig` describing a scrape target |
| `DataCenterResource` | `PrometheusRule` with energy-accounting recording rules |

PromQL template ConfigMaps are optional inputs for `DataCenterResource` expressions. 
Changes to a directly referenced template ConfigMap trigger reconciliation of the referring resources; the controller reads these ConfigMaps.

## SNMP configuration lifecycle

Read from top to bottom for step-by-step SNMP configuration procedure. Each arrow points from the participant performing an action to its target. 
The Secrets participant represents the three distinct Secrets listed below the diagram.
The Job reads a mounted Secret; it does not write Secrets or need Kubernetes API credentials.

```kroki {_type=d2 _output=embed}
shape: sequence_diagram
controller: "Chantico controller" {
  style.fill: "#e8f0fb"
  style.stroke: "#326CE5"
}
secrets: "Secrets" {
  style.fill: "#ffffff"
  style.stroke: "#94a3b8"
}
generator: "Generator Job" {
  style.fill: "#ffffff"
  style.stroke: "#94a3b8"
}
mibs: "MIBs volume" {
  style.fill: "#ffffff"
  style.stroke: "#94a3b8"
}
exporter: "SNMP Exporter" {
  style.fill: "#ffffff"
  style.stroke: "#94a3b8"
}
controller -> secrets: "1. Write generator input"
controller -> generator: "2. Create Job"
generator -> secrets: "3. Read mounted input"
generator -> mibs: "4. Read MIBs"
generator -> secrets: "5. Apply per-device fragment"
generator -> controller: "6. Job completion observed"
controller -> secrets: "7. Check UID label and adopt fragment"
controller -> secrets: "8. Read fragments and write merged config"
controller -> exporter: "9. Reload exporter"
exporter -> secrets: "10. Mount merged config"
exporter -> mibs: "11. Read MIBs"
```

### Configuration and storage

| Configuration | Kind and name | Written by | Read by |
| --- | --- | --- | --- |
| Generator input | Secret `chantico-snmp-generator-<device>` | Controller | Generator Job, through its read-only mount |
| Per-device SNMP fragment | Secret `chantico-snmp-fragment-<device>`, labelled with the device UID | Generator Job (uploader), adopted by the MeasurementDevice | Controller, when merging |
| Merged SNMP config | Secret `chantico-snmp-config` | Controller | SNMP exporter, through its read-only mount |

1. The file browser manages MIBs in `snmp/mibs/` on the MIBs volume. The generator mounts that directory read-only.
2. The generator writes its output to an emptyDir shared only with the uploader container in the same pod. The uploader applies the fragment Secret directly and labels it with the device UID. The MIBs volume is not written to by the generator.
3. After Job success, the controller checks the UID label and adopts the fragment by setting the MeasurementDevice as its controller. A fragment without the matching label is not adopted.
4. The controller merges the fragments and triggers an exporter rollout when the merged configuration changes. The exporter mounts only the merged Secret, not the individual fragments.
