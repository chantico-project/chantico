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

## Configurating storage

The Chantico chart creates two persistent volumes:

- `pvc`: claim with data shared by the controller, SNMP generator jobs, filebrowser and Prometheus.
- `victoriaMetrics.persistence`: settings of the claim template of the VictoriaMetrics StatefulSet.

By default, both claims use the default storage class of the cluster. Override `storageClass` when installing or upgrading Chantico. Each block also accepts `size`, `accessModes` and `volumeName`.

```bash
helm install chantico oci://ghcr.io/chantico-project/charts/chantico -n chantico --create-namespace \
  --set persistence.storageClass="STORAGE_CLASS_NAME"
```

The shared claim name is configured with `global.persistentVolumeClaimName`. To use an existing claim, set its name and disable creation with `persistence.enabled=false`.

### Global parameters
The `global` section applies to all Chantico components:

- `global.imageRegistry` replaces the registry host of all image repositories, for example to use a mirror of the images in a private registry.
- `global.imagePullSecrets` lists the names of the secrets used to pull images from a private registry.
- `global.defaultStorageClass` is used by the claims that do not set a `storageClass` of their own.

### Image parameters
Each component has an `image` block with `registry`, `repository`, `tag`, `digest`, `pullPolicy` and `pullSecrets`. A non-empty `digest` is used instead of the `tag`. Pull secrets from `global.imagePullSecrets` are combined with the ones of the component. `global.imageRegistry`, when set, takes precedence over the `registry` of each component. The `initImage` of `filebrowser` and the `vmalert` image of `victoriaMetrics` are configured the same way.

```bash
helm install chantico oci://ghcr.io/chantico-project/charts/chantico -n chantico --create-namespace \
  --set controller.image.digest="sha256:DIGEST" \
  --set controller.image.pullSecrets[0]="controller-pull-secret"
```

### VictoriaMetrics storage

VictoriaMetrics runs as a StatefulSet that creates its own claim, `chantico-volume-mount-chantico-victoriametrics-0`, from a claim template. Set a different storage class or size with `victoriaMetrics.persistence`.

```bash
helm install chantico oci://ghcr.io/chantico-project/charts/chantico -n chantico --create-namespace \
  --set victoriaMetrics.persistence.storageClass="STORAGE_CLASS_NAME" \
  --set victoriaMetrics.persistence.size="10Gi"
```

Set `victoriaMetrics.persistence.enabled=false` to use an `emptyDir` instead, which is cleared on restart. The claim is not removed when the StatefulSet or release is deleted, so VictoriaMetrics data is kept. VictoriaMetrics stores its data in the `victoria-metrics/` directory of its claim.

You can list the storage classes available on your cluster with kubectl.

```bash
kubectl get storageclass
```

### Prometheus storage

Prometheus stores its timeseries database on a claim created by the Prometheus Operator from `prometheus.persistence`, so the data survives pod restarts. 

Set a different storage class or size with `prometheus.persistence.storageClass` and `prometheus.persistence.size`.

Using Prometheus without an attached claim is also possible, by using `prometheus.persistence.enabled=false`, which then falls back to an `emptyDir` that is cleared on restart.

### Multi-node clusters

With the default `ReadWriteOnce` access mode, the shared volume can only be attached to one node. The chart and the controller therefore schedule all pods that use it, including SNMP generator jobs and Prometheus, on the same node. Required pod affinity selects pods using the same claim in the same namespace and uses `kubernetes.io/hostname` as the topology key.

VictoriaMetrics has its own claim and no affinity to the shared volume, so it can run on a different node.

Use a CSI storage class for multi-node deployments. The `hostPath` PV is not part of the chart; it only exists in the local development environment (`dev/k8s/pv.yaml`).

## Exposing Chantico services

Kubernetes provides several ways to expose Chantico and its related services to the outside world, and the best approach depends on what kind of cluster Chantico will be deployed on. The following sections outline the best practices and caveats of the several approaches.

### Exposing with port forwarding

Port forwarding tunnels a local port to a Service through the Kubernetes API, for as long as the command runs, and only for the user running it:

```bash
kubectl -n chantico port-forward svc/chantico-prometheus 9090:9090
kubectl -n chantico port-forward svc/chantico-victoriametrics 8428:8428
kubectl -n chantico port-forward svc/chantico-grafana 3000:3000
```

The services are then available at `http://localhost:<port>`.

### Exposing with the Gateway API

The chart can expose Grafana, the filebrowser and the visualisation webapp through [Gateway API](https://gateway-api.sigs.k8s.io/) `HTTPRoute` resources. This requires a cluster with the Gateway API CRDs and a `Gateway`. Routes are only rendered when `gateway.enabled=true` and the `gateway.networking.k8s.io/v1` API is available.

```bash
helm upgrade --install chantico oci://ghcr.io/chantico-project/charts/chantico -n chantico \
  --set gateway.enabled=true \
  --set gateway.parentRefs[0].name=my-gateway \
  --set gateway.parentRefs[0].namespace=gateway-system \
  --set gateway.hostnames[0]=chantico.example.com
```

Each service is routed on a path prefix configured in `gateway.routes.<name>.path` and can be switched off with `gateway.routes.<name>.enabled=false`. The filebrowser is started with a matching base URL. Grafana must be configured to serve from its sub path, for example with `--set 'kube-prometheus-stack.grafana.grafana\.ini.server.root_url=http://localhost:8080/grafana/'` and `--set 'kube-prometheus-stack.grafana.grafana\.ini.server.serve_from_sub_path=true'`.

Prometheus and VictoriaMetrics can be routed as well (`gateway.routes.prometheus` and `gateway.routes.victoriaMetrics`, both disabled by default). They have no authentication and they do not work from a sub path, so they require a dedicated hostname:

```bash
  --set gateway.routes.prometheus.enabled=true \
  --set gateway.routes.prometheus.hostnames[0]=prometheus.example.com
```

### Exposing with an Ingress

Alternatively, the same services can be exposed through an [Ingress](https://kubernetes.io/docs/concepts/services-networking/ingress/), with one Ingress per route. Ingresses are only rendered when `ingress.enabled=true`. Set `ingress.className` to the IngressClass of your ingress controller and optionally add TLS:

```bash
helm upgrade --install chantico oci://ghcr.io/chantico-project/charts/chantico -n chantico \
  --set ingress.enabled=true \
  --set ingress.className=nginx \
  --set ingress.hostnames[0]=chantico.example.com \
  --set ingress.tls[0].hosts[0]=chantico.example.com \
  --set ingress.tls[0].secretName=chantico-tls
```

Routes are configured in `ingress.routes.<name>` in the same way as `gateway.routes`, including their path prefix, `enabled` flag and `hostnames`. Grafana, the filebrowser base URL and the restrictions for Prometheus and VictoriaMetrics apply as described above. A TLS entry is added to a route's Ingress only when one of its hosts matches the route hostnames.

### Exposing with an internal load balancer

Prometheus and VictoriaMetrics can also be exposed in your private network with a `LoadBalancer` Service, without making them reachable from the outside.

The load balancer Services are configured the same way for both, under `prometheus.service` and `victoriaMetrics.service`:

- `annotations`: Use these to request an internal load balancer.
- `labels`: Extra labels, for example to match the service selector of an IP pool. The Services always have the label `app: chantico-prometheus` or `app: chantico-victoriametrics`.
- `loadBalancerIP`: Requested IP address of the load balancer.
- `loadBalancerClass`: Load balancer implementation to use.
- `loadBalancerSourceRanges`: CIDRs that are allowed to reach the load balancer.

`loadBalancerIP`, `loadBalancerClass` and `loadBalancerSourceRanges` are only applied when the Service type is `LoadBalancer`. `loadBalancerIP` is deprecated since Kubernetes 1.24, so prefer the annotation of your load balancer implementation to request a specific IP.

#### MetalLB and Cilium

In clusters without a cloud provider, [MetalLB](https://metallb.io/usage/) and [Cilium LB IPAM](https://docs.cilium.io/en/stable/network/lb-ipam/) assign addresses from IP pools to `LoadBalancer` Services. Both are configured with the values above:

| Purpose | MetalLB | Cilium |
|---------|---------|--------|
| Request specific IPs | `annotations`: `metallb.io/loadBalancerIPs: <ip>` | `annotations`: `lbipam.cilium.io/ips: <ip>` |
| Select an IP pool | `annotations`: `metallb.io/address-pool: <pool>` | `labels` matching the `serviceSelector` of a `CiliumLoadBalancerIPPool` |
| Share one IP between Prometheus and VictoriaMetrics | `annotations`: `metallb.io/allow-shared-ip: <key>`, same key on both | `annotations`: `lbipam.cilium.io/sharing-key: <key>`, same key on both |
| Select how the IP is announced | `labels` matching the `serviceSelectors` of an `L2Advertisement` or `BGPAdvertisement` | `loadBalancerClass`: `io.cilium/l2-announcer` or `io.cilium/bgp-control-plane` |

For example, to expose both on one IP address from a MetalLB pool named `chantico`:

```yaml
prometheus:
  service: &lb
    type: LoadBalancer
    annotations:
      metallb.io/address-pool: chantico
      metallb.io/allow-shared-ip: chantico
    loadBalancerSourceRanges: [10.0.0.0/8]
victoriaMetrics:
  service: *lb
```

With Cilium, the same is done with labels for the pool and the sharing key annotation:

```yaml
prometheus:
  service: &lb
    type: LoadBalancer
    labels:
      lb-pool: chantico # matched by the serviceSelector of the CiliumLoadBalancerIPPool
    annotations:
      lbipam.cilium.io/sharing-key: chantico
    loadBalancerSourceRanges: [10.0.0.0/8]
victoriaMetrics:
  service: *lb
```

Cilium ignores Services with a `loadBalancerClass` that it does not handle, without reporting a condition.

#### Finding the load balancer address

The load balancer implementation writes the assigned address to the standard `status.loadBalancer.ingress` field of the Service. MetalLB, Cilium and cloud providers all use this field, so external components can discover the address through the Kubernetes API:

```bash
kubectl -n chantico get svc chantico-prometheus chantico-victoriametrics
kubectl -n chantico get svc chantico-prometheus -o jsonpath='{.status.loadBalancer.ingress[0].ip}'
```

```yaml
status:
  loadBalancer:
    ingress:
      - ip: 192.168.1.240
        ipMode: VIP
```

- Some cloud providers, such as AWS, set `hostname` instead of `ip`.
- `ipMode` is `VIP` when traffic is delivered to the nodes with the address as destination, and `Proxy` when the load balancer proxies it.
- An `EXTERNAL-IP` of `<pending>` means that no address has been assigned. Check the events with `kubectl -n chantico describe svc <name>` (MetalLB) or the `io.cilium/lb-ipam-request-satisfied` entry in `status.conditions` (Cilium).

## High availability

Some of the Chantico components can run with multiple replicas, which keeps them available when a pod is restarted or deleted. All replicas are 1 by default.

| Component | Value | Behavior with more replicas |
|-----------|-------|-----------------------------|
| Controller | `controller.replicas` | Replicas are standbys. One is elected leader and another takes over when it fails. |
| SNMP exporter | `snmp.replicas` | All replicas serve requests behind the `chantico-snmp` Service. |
| Visualisation webapp | `visualisationWebapp.replicas` | All replicas serve requests behind the Service. |
| Prometheus | `prometheus.replicas` | Every replica scrapes all targets and has its own claim. The `chantico-prometheus` Service balances queries over the replicas. |

When Prometheus has more than one replica, the chart removes the per-replica label from its time series and starts VictoriaMetrics with `-dedup.minScrapeInterval=10s`, so VictoriaMetrics stores one sample for the data that each replica forwards.

The following components do not support high availability:

- **VictoriaMetrics** is a single instance. It keeps working after a pod restart, but is unavailable while its pod is down. Running more replicas does not replicate its data.
- **Filebrowser** has a local database and always runs a single replica.
- **Grafana** is configured through `kube-prometheus-stack.grafana`.
- **Node failures.** With the default `ReadWriteOnce` access mode, the pods that use the shared volume run on the same node (see [Multi-node clusters](#multi-node-clusters)), so replicas of the controller do not protect against that node failing. Use a `ReadWriteMany` storage class with `persistence.accessModes` for that.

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
1. With the MIB files, measurement devices and physical measurements in place, the targets should be accessible and scrapeable in Prometheus. [Port forward](#exposing-with-port-forwarding) the Prometheus service to validate the result of this setup. If done successful one should see a timeseries of the requested value(s).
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
