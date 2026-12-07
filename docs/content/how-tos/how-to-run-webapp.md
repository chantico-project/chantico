---
title: "How to run the webapp"
weight: 90
menus:
  main:
    parent: howto
---

## Webapp

Chantico provides a webapp that visualizes the parent-child relationships of DataCenterResource objects. It requires access to a Kubernetes cluster that contains the CRD DataCenterResource.

### Run the webapp from the Helm chart

The Helm chart does not deploy the webapp by default. Enable it when installing Chantico:

```sh
helm install chantico oci://ghcr.io/chantico-project/charts/chantico -n chantico --create-namespace --set visualisationWebapp.include=true
```

To run the webapp in read-only mode, where nodes can be viewed but not created, edited, or deleted, also set `visualisationWebapp.readOnly=true`:

```sh
helm install chantico oci://ghcr.io/chantico-project/charts/chantico -n chantico --create-namespace --set visualisationWebapp.include=true --set visualisationWebapp.readOnly=true
```

The webapp Service is internal to the cluster by default. Forward it to your machine and open [http://localhost:8080](http://localhost:8080):

```sh
kubectl port-forward -n chantico service/chantico-visualisation-webapp 8080:80
```

#### Use a locally built image in the development cluster

When using the local development environment, `make cluster-configure` deploys 
the webapp with the image from GHCR by default
(`ghcr.io/chantico-project/images/chantico-visualisation-webapp:<current-version>`). 
During development on the webapp, the image can be built and loaded into the 
Kind cluster manually:

```sh
make docker-build-visualisation-webapp cluster-load-visualisation-webapp cluster-configure \
  VISUALISATION_WEBAPP_REPOSITORY=chantico-visualisation-webapp \
  VISUALISATION_WEBAPP_TAG=dev
```

After rebuilding the image with the tag, load it and restart the
deployment to pick up the changes:

```sh
make docker-build-visualisation-webapp cluster-load-visualisation-webapp \
  VISUALISATION_WEBAPP_REPOSITORY=chantico-visualisation-webapp \
  VISUALISATION_WEBAPP_TAG=dev
kubectl rollout restart -n chantico deployment/chantico-visualisation-webapp
```

### TL;DR
```sh
# Run webapp
go run cmd/webapp/main.go

# Run webapp in read-only mode
READ_ONLY=true go run cmd/webapp/main.go
```

### Configuration

We currently allow environment variables to configure the webapp:
- PORT (default: 8080, port number for http server)
- KUBECONFIG (path to kubernetes config; when unset, the default loading rules apply, i.e. ~/.kube/config, or in-cluster config when running in a cluster)
- READ_ONLY (default: false; when true, creating, editing, and deleting DataCenterResources is rejected with HTTP 403 and the add and edit controls are hidden. Browsing and the graph still work. Accepts boolean values such as `true` or `false`; any other value stops the webapp at startup)

### Example

```sh
# 1. Add the CRD DataCenterResource to your cluster
kubectl apply --file config/crds/bases/chantico-project.github.io_datacenterresources.yaml

# 2. Add CR DataCenterResource to your cluster. You may use this example file.
kubectl apply --file config/samples/example-webapp-demo.yaml 

# 3. Run the webapp. Open in webbrowser.
go run cmd/webapp/main.go
```


### Limitations

The current implementation is basic. There is currently no visual distinction between making a reference to an existing parent, and referencing a non-existing parent. It also doesn't show error messages from the controller.


