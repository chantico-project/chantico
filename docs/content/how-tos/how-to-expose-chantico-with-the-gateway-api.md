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

A Gateway API implementation and its CRDs. Follow the Gateway API [getting started guide](https://gateway-api.sigs.k8s.io/guides/getting-started/introduction/) to install them; see [this list](https://gateway-api.sigs.k8s.io/docs/implementations/list/#conformant) for the available implementations. The implementation provides a `GatewayClass`:

```bash
kubectl get gatewayclass
```

The examples below expose the components on `<component>.chantico.example.com`. Replace this domain with your own.

## Configure the Chantico routes

For the components `webapp`, `filebrowser`, `prometheus` or `victoriaMetrics`, define routes with the gateway system of choice. Grafana uses the route of its subchart, `kube-prometheus-stack.grafana.route.main`, with the same keys. Each route forwards all paths to the root of the component, so give every component its own hostname. Put the configuration in a values file, e.g. `chantico-routes.yaml`:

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

For each enabled component the chart creates an HTTPRoute that sends all requests for its hostname to its Service. For the webapp:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: chantico-visualisation-webapp
  namespace: chantico
spec:
  parentRefs:
    - name: chantico-gateway
      namespace: gateway-system
      sectionName: https
  hostnames:
    - webapp.chantico.example.com
  rules:
    - backendRefs:
        - name: chantico-visualisation-webapp
          port: 80
```

To manage the routes outside the chart, leave `httpRoute.enabled` off and apply such HTTPRoutes yourself. The Services and ports are:

| Component | Service | Port |
|---|---|---|
| Webapp | `chantico-visualisation-webapp` | 80 |
| File Browser | `chantico-filebrowser` | 80 |
| Prometheus | `chantico-prometheus` | 9090 |
| VictoriaMetrics | `chantico-victoriametrics` | 8428 |
| Grafana | `chantico-stack-grafana` | 80 |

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