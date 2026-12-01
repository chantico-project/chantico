---
title: "How to expose Chantico with the Gateway API"
menus:
  main:
    parent: howto
    weight: 20
---

All Chantico Services are of type `ClusterIP` by default. The chart can create a [Gateway API](https://gateway-api.sigs.k8s.io/) `HTTPRoute` for the webapp, File Browser, Prometheus, VictoriaMetrics and Grafana, so that they are reachable through a `Gateway` of your cluster.

> **Security note**: Only expose components on trusted networks, with HTTPS. Please be aware that the webapp, Prometheus and VictoriaMetrics run without authentication and the File Browser and Grafana run with default credentials.

## Prerequisites

- The Gateway API CRDs (`gateway.networking.k8s.io/v1`).
- A Gateway API implementation, see the [list of implementations](https://gateway-api.sigs.k8s.io/implementations/).

## Create a Gateway

The example below terminates TLS for `*.chantico.example.com` with the certificate in Secret `chantico-tls`, and only accepts routes from the `chantico` namespace. Replace `gatewayClassName` with the GatewayClass of your implementation (`kubectl get gatewayclass`); with Envoy Gateway, first create the GatewayClass:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: GatewayClass
metadata:
  name: chantico-gatewayclass
spec:
  controllerName: gateway.envoyproxy.io/gatewayclass-controller
---
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: chantico-gateway
  namespace: gateway-system
spec:
  gatewayClassName: chantico-gatewayclass
  listeners:
    - name: https
      protocol: HTTPS
      port: 443
      hostname: "*.chantico.example.com"
      tls:
        mode: Terminate
        certificateRefs:
          - kind: Secret
            name: chantico-tls
      allowedRoutes:
        namespaces:
          from: Selector
          selector:
            matchLabels:
              kubernetes.io/metadata.name: chantico
```

The Secret `chantico-tls` must be of type `kubernetes.io/tls` and live in the namespace of the Gateway. Point the DNS records of the hostnames to the address in the status of the Gateway:

```bash
kubectl get gateway -n gateway-system chantico-gateway -o jsonpath='{.status.addresses[0].value}'
```

## Configure the routes

Each component has the same `httpRoute` values:

| Value | Description |
|---|---|
| `<component>.httpRoute.enabled` | Create the route (default `false`) |
| `<component>.httpRoute.parentRefs` | Gateways to attach to |
| `<component>.httpRoute.hostnames` | Hostnames of the route |
| `<component>.httpRoute.annotations` | Annotations of the route |

where `<component>` is `webapp`, `filebrowser`, `prometheus` or `victoriaMetrics`. Grafana uses the route of its subchart, `kube-prometheus-stack.grafana.route.main`, with the same keys. Each route forwards all paths to the root of the component, so give every component its own hostname.

Put the configuration in a values file, e.g. `chantico-routes.yaml`:

```yaml
webapp:
  enabled: true
  httpRoute:
    enabled: true
    parentRefs:
      - name: chantico-gateway
        namespace: gateway-system
        sectionName: https
    hostnames: [webapp.chantico.example.com]
filebrowser:
  httpRoute:
    enabled: true
    parentRefs:
      - name: chantico-gateway
        namespace: gateway-system
        sectionName: https
    hostnames: [filebrowser.chantico.example.com]
prometheus:
  httpRoute:
    enabled: true
    parentRefs:
      - name: chantico-gateway
        namespace: gateway-system
        sectionName: https
    hostnames: [prometheus.chantico.example.com]
victoriaMetrics:
  httpRoute:
    enabled: true
    parentRefs:
      - name: chantico-gateway
        namespace: gateway-system
        sectionName: https
    hostnames: [victoriametrics.chantico.example.com]
kube-prometheus-stack:
  grafana:
    grafana.ini:
      server:
        root_url: https://grafana.chantico.example.com
    route:
      main:
        enabled: true
        parentRefs:
          - name: chantico-gateway
            namespace: gateway-system
            sectionName: https
        hostnames: [grafana.chantico.example.com]
```

The Grafana `root_url` makes Grafana generate links and redirects with the public hostname. Leave out the components that you do not want to expose.

Install or upgrade Chantico with the values file:

```bash
helm upgrade --install chantico oci://ghcr.io/chantico-project/charts/chantico \
  -n chantico --create-namespace -f chantico-routes.yaml
```

## Verify the routes

Check that the Gateway accepted the routes. The `Accepted` and `ResolvedRefs` conditions of each parent must be `True`:

```bash
kubectl get httproute -n chantico
kubectl get httproute -n chantico chantico-prometheus -o jsonpath='{.status.parents[*].conditions}'
```

Then open the hostnames in a browser, or test a route with `curl`:

```bash
curl https://prometheus.chantico.example.com/-/ready
```
