---
title: "Prometheus monitoring configuration with physical measurement resource"
weight: 25
---

This document describes the role of the `PhysicalMeasurement` custom resource in 
the configuration of Chantico components. It explains the design and data model, 
particularly how it differs from other custom resources.

Whereas the `MeasurementDevice` custom resource describes a type of device and 
*how* it could be monitored (with SNMP authentication and walks), the 
`PhysicalMeasurement` custom resource describes the actual endpoint that is to 
be monitored, i.e., *where* the device is located. This is important to make use 
of the defined SNMP exporter authentications and modules to point at a specific 
IP address to actually obtain metrics. This is what Prometheus does to scrape 
the metrics: provide the parameters to the SNMP exporter to obtain the metrics 
from a specific device, with a selected authentication setting and module.

## Fields

| Field | Type | Description |
|---|---|---|
| `metadata.name` | `string` | The name of the resource. This is used to reference the resource in instances of other custom resource definitions. |
| `spec.type` | `string` | The measurement type: `snmp` (default) or `prometheus-exporter`. |
| `spec.ip` | ` string` | The hostname or IP address of the physical device that is to be monitored. |
| `spec.metricsPath` | `string` | Optional HTTP path to scrape for metrics. Defaults to `/snmp` for `snmp` measurements and `/metrics` for `prometheus-exporter` measurements. |
| `spec.measurementDevice` | `string` | Reference to the name of the `MeasurementDevice` resource that describes the type of device and how it is to be monitored (authentication and walks). |
| `spec.additionalLabels` | `map[string]string` | Optional additional labels to add to the Prometheus scrape configuration for this resource. This can be used to add custom labels to the metrics scraped from this device. |

The controller checks the measurement type during validation, before configuring
scrape targets. Unsupported types set the `Validated` condition to `False` with
reason `InvalidSpec` and stop reconciliation with an error.

Besides the `ScrapeConfig`, the controller creates a `PrometheusRule` named 
`physicalmeasurement-<name>` with health alerts for the measurement. These 
alerts set two health conditions on the resource:

| Condition | `False` when |
|---|---|
| `ScrapeConfigLoaded` | Prometheus has no scrape pool for the `ScrapeConfig` for 15 seconds (`ChanticoScrapeConfigNotLoaded`). |
| `EndpointReachable` | The scrape of the target fails for 25 seconds (`ChanticoEndpointUnreachable`). |

The controller sets both conditions to `True` with reason `AwaitingAlert` when 
they are missing after the `ScrapeConfig` is applied. Afterwards, only alerts 
change them; see 
[health tracking](../prometheus-operator.md#health-tracking).

### Checking the health

`kubectl get` shows both health conditions as columns, `LOADED` for 
`ScrapeConfigLoaded` and `REACHABLE` for `EndpointReachable`:

```bash
kubectl -n chantico get physicalmeasurements
```

```text
NAME                           READY   REASON       LOADED   REACHABLE   AGE
physicalmeasurement-bm1        True    Reconciled   True     True        3m17s
physicalmeasurement-pdu1-out   True    Reconciled   True     False       3m17s
physicalmeasurement-pdu2-out   True    Reconciled   True     True        3m17s
```

`True` means that Prometheus reports no problem for that condition. `Ready` 
only covers the work of the controller itself, so a resource can be `Ready` 
while Prometheus cannot scrape it.

To see what changed recently, describe the resource. Every alert notification 
adds an event at the end of the output (cropped here):

```bash
kubectl -n chantico describe physicalmeasurement physicalmeasurement-pdu1-out
```

```text
Events:
  Type     Reason       Age                From                    Message
  ----     ------       ----               ----                    -------
  Warning  AlertFiring  4s (x2 over 5m4s)  chantico-alert-webhook  EndpointReachable: Scraping endpoint unreachable:1161 fails
```

While an alert fires, Alertmanager repeats it every 5 minutes, which counts up 
the same event as long as the message stays the same. Kubernetes deletes 
events after a while (one hour by default), so the events only show recent 
changes.

The conditions themselves are the lasting state. They are in the YAML of the 
resource (cropped here):

```bash
kubectl -n chantico get physicalmeasurement physicalmeasurement-pdu1-out -o yaml
```

```yaml
status:
  conditions:
  - lastTransitionTime: "2026-12-04T12:47:13Z"
    message: Reconciliation completed successfully
    observedGeneration: 2
    reason: Reconciled
    status: "True"
    type: Ready
  - lastTransitionTime: "2026-12-04T12:47:13Z"
    message: Target configuration is up to date
    observedGeneration: 2
    reason: Reconciled
    status: "True"
    type: Applied
  - lastTransitionTime: "2026-12-04T12:50:25Z"
    message: Scraping endpoint unreachable:1161 fails
    observedGeneration: 2
    reason: AlertFiring
    status: "False"
    type: EndpointReachable
  - lastTransitionTime: "2026-12-04T12:47:13Z"
    message: No health alert has fired
    observedGeneration: 1
    reason: AwaitingAlert
    status: "True"
    type: ScrapeConfigLoaded
  - lastTransitionTime: "2026-12-04T12:47:13Z"
    message: Validation successful
    observedGeneration: 2
    reason: Reconciled
    status: "True"
    type: Validated
```

The conditions are sorted by type, with `Ready` first and the others 
alphabetically, so the last condition in the list is not the most recent one. 
Find a condition by its `type`; `lastTransitionTime` is when its status last 
changed. The reason of a health condition tells where its state comes from:

- `AwaitingAlert`: no alert has fired since the controller set the condition.
- `AlertingDisabled`: the condition is `Unknown`, because the controller runs 
  with alerting disabled.
- `AlertFiring`: the condition is `False`; the message lists the summaries of 
  the firing alerts.
- `AlertResolved`: the alerts fired before and are resolved now.

A script can check one condition without waiting; the command fails when the 
condition is not `True`:

```bash
kubectl -n chantico wait physicalmeasurement/physicalmeasurement-pdu1-out \
  --for=condition=EndpointReachable=True --timeout=0
```

Note that the `ip` field may be anything that is resolvable by the SNMP exporter 
instance, including hostnames, fully qualified domain names and IP addresses. 
Hostnames are only used in mock/development/demonstration environments, where 
the SNMP exporter uses the Kubernetes domain name resolution to resolve the 
hostname to a service living in the same namespace, such as the [mock SNMP 
device](../../how-tos/how-to-run-the-mock-snmp-device.md) that is used for 
development and testing. The IP address needs to point to the monitored device 
on the subnet that the kubernetes cluster is able to reach, i.e., it requires 
that the subnet is attached and has routes defined on the cluster nodes. Often, 
such SNMP devices have their endpoints attached on a private management network, 
to avoid exposing them to the public internet and reducing IP address allocation 
for such purposes. In such cases, the management network needs to be stretched 
to the routers that the cluster nodes connect to, to allow them to access those 
devices. This is relevant during the deployment of chantico in production.
