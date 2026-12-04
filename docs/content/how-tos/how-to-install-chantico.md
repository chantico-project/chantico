---
title: "How to install Chantico"
weight: 20
menus:
  main:
    parent: howto
---

## Installation of Chantico from OCI Registry

The easiest option to install Chantico into your k8s cluster is by using the helm package from the OCI Registry.

```bash
helm install chantico oci://ghcr.io/chantico-project/charts/chantico -n chantico --create-namespace # Latest version
```

- The command above installs the latest version of Chantico. See available [chart versions](https://github.com/chantico-project/chantico/pkgs/container/charts%2Fchantico). Also check out the [releases](https://github.com/chantico-project/chantico/releases) or the [changelog](/technical/changelog.md) on the documentation website for the list of changes throughout the version history.

- Inspect the [values.yaml](https://github.com/chantico-project/chantico/blob/main/chart/values.yaml) file to see what parameters can be provided. For example, excluding the Chantico controller from the installation can be done with `--set controller.enabled=false`.

## Upgrading using OCI Registry

To upgrade an existing chantico deployment to a new version, run `helm upgrade` with the new version provided.

```bash
helm upgrade chantico oci://ghcr.io/chantico-project/charts/chantico --version <version> -n chantico
```

## Prometheus Operator dependency

Chantico configures Prometheus through [Prometheus Operator](https://prometheus-operator.dev/). The Chantico chart depends on the [kube-prometheus-stack](https://github.com/prometheus-community/helm-charts/tree/main/charts/kube-prometheus-stack) chart, which installs the operator, its CRDs and Grafana. Only these components are enabled; Alertmanager, node exporter, kube-state-metrics and the default rules are disabled. Chantico then creates a `Prometheus` resource that the operator turns into a running Prometheus instance.

Grafana is configured under the `kube-prometheus-stack.grafana` key in the chart values, for example:

```bash
helm install chantico oci://ghcr.io/chantico-project/charts/chantico -n chantico --create-namespace --set kube-prometheus-stack.grafana.adminPassword=<password>
```

See [Prometheus Operator integration](/technical/prometheus-operator.md) for details.

## Using an alternative storage class

The Chantico chart creates two persistent volumes:

- `pvc`: claim with data shared by the controller, SNMP generator jobs, filebrowser and Prometheus.
- `victoriaMetrics.pvc`: settings of the claim template of the VictoriaMetrics StatefulSet.

By default, both claims use the default storage class of the cluster. Override `storageClassName` when installing or upgrading Chantico. Each block also accepts `storage`, `accessModes` and `volumeName`.

```bash
helm install chantico oci://ghcr.io/chantico-project/charts/chantico -n chantico --create-namespace \
  --set pvc.storageClassName="STORAGE_CLASS_NAME"
```

The shared claim name is configured with `persistentVolumeClaimName`. To use an existing claim, set its name and disable creation with `pvc.enabled=false`. Disabling creation does not disable the volume mount.

### VictoriaMetrics storage

VictoriaMetrics runs as a StatefulSet that creates its own claim, `chantico-volume-mount-chantico-victoriametrics-0`, from a claim template. Set a different storage class or size with `victoriaMetrics.pvc`.

```bash
helm install chantico oci://ghcr.io/chantico-project/charts/chantico -n chantico --create-namespace \
  --set victoriaMetrics.pvc.storageClassName="STORAGE_CLASS_NAME" \
  --set victoriaMetrics.pvc.storage="10Gi"
```

To bind the claim to a specific existing volume, set `victoriaMetrics.pvc.volumeName`. The claim is not removed when the StatefulSet or release is deleted, so VictoriaMetrics data is kept. VictoriaMetrics stores its data in the `victoria-metrics/` directory of its claim.

You can list the storage classes available on your cluster with kubectl.

```bash
kubectl get storageclass
```

### Prometheus storage

Prometheus stores its timeseries database on a claim created by the Prometheus Operator from `prometheus.pvc`, so the data survives pod restarts. 

Set a different storage class or size with `prometheus.pvc.storageClassName` and `prometheus.pvc.storage`.

Using Prometheus without an attached `pvc` is also possible, by using `prometheus.pvc.enabled=false`, which then falls back to an `emptyDir` that is cleared on restart.

### Multi-node clusters

With the default `ReadWriteOnce` access mode, the shared volume can only be attached to one node. The chart and the controller therefore schedule all pods that use it, including SNMP generator jobs and Prometheus, on the same node. Required pod affinity selects pods using the same claim in the same namespace and uses `kubernetes.io/hostname` as the topology key.

VictoriaMetrics has its own claim and no affinity to the shared volume, so it can run on a different node.

Use a CSI storage class for multi-node deployments. The `hostPath` PV is not part of the chart; it only exists in the local development environment (`dev/k8s/pv.yaml`).

## Exposing services with the Gateway API

The chart can expose Grafana, the filebrowser and the visualisation webapp through [Gateway API](https://gateway-api.sigs.k8s.io/) `HTTPRoute` resources. This requires a cluster with the Gateway API CRDs and a `Gateway`. Routes are only rendered when `gateway.enabled=true` and the `gateway.networking.k8s.io/v1` API is available.

```bash
helm upgrade --install chantico oci://ghcr.io/chantico-project/charts/chantico -n chantico \
  --set gateway.enabled=true \
  --set gateway.parentRefs[0].name=my-gateway \
  --set gateway.parentRefs[0].namespace=gateway-system \
  --set gateway.hostnames[0]=chantico.example.com
```

Each service is routed on a path prefix configured in `gateway.routes.<name>.path` and can be switched off with `gateway.routes.<name>.enabled=false`. The filebrowser is started with a matching base URL. Grafana must be configured to serve from its sub path, for example with `kube-prometheus-stack.grafana.grafana.ini.server.root_url` and `kube-prometheus-stack.grafana.grafana.ini.server.serve_from_sub_path=true`.

Prometheus and VictoriaMetrics can be routed as well (`gateway.routes.prometheus` and `gateway.routes.victoriaMetrics`, both disabled by default). They have no authentication and they do not work from a sub path, so they require a dedicated hostname:

```bash
  --set gateway.routes.prometheus.enabled=true \
  --set gateway.routes.prometheus.hostnames[0]=prometheus.example.com
```

## Watching resources in different namespaces

By default, the Chantico controller manages resources in the namespace it is deployed in.
If you want it to watch resources in a different namespace, you can override the `controller.watchNamespace` value when installing or upgrading Chantico. You can set this value to a single namespace or to an asterisk to give access to the managed resources in all namespaces.

```bash
helm install chantico oci://ghcr.io/chantico-project/charts/chantico -n chantico --create-namespace --set controller.watchNamespace="*"
```

## Getting started with the deployed Chantico

After Chantico is successfully deployed on your cluster, you can start making use of it for measuring your datacenter hardware of interest. Currently this can only be done with manual configuration, until a more automated approach has been implemented. Chantico inherently configures SNMP walks for endpoints by means of `MIB` and `.yaml` files. The steps of configuring this typically follows the following how-to guides:

1. [How to register an SNMP device type](how-to-register-an-snmp-device-type.md) - Upload the MIB files to use and make `.yaml` files for measurement devices. Also see the example at `config/samples/chantico_v1alpha1_measurementdevice_mock.yaml`.
1. [How to register a physical SNMP device](how-to-register-a-physical-snmp-device.md) - Define IP address(es) of interest in physical measurement `.yaml` file. Example at `config/samples/chantico_v1alpha1_physicalmeasurement.yaml`.
1. With the MIB files, measurement devices and physical measurements in place, the targets should be accessible and scrapeable in Prometheus. Perform port forwarding on the Prometheus deployment to validate the result of this setup. If done successful one should see a timeseries of the requested value(s).
1. [How to register data center resources](how-to-register-data-center-resources.md) When desired, encapsulate data center structure using data center resources.

### Uninstall Chantico on K8s cluster

1. Remove Chantico together with dependencies like CRDs:

```bash
helm uninstall chantico -n chantico
```

2. Optionally, delete the namespace:

```bash
kubectl delete namespace chantico
```
