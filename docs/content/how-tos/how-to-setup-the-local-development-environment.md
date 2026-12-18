---
title: "How to set-up the local development environment"
weight: 10
menus:
  main:
    parent: howto
---

### Prerequisites

The development currently supports [WSL2](https://github.com/microsoft/WSL), 
MacOS and UNIX based environment.

It requires the following packages:

- go version v1.26.4+ (v1.27+ to install the tools listed below, including 
  Hugo for building the documentation)
- make version 4.3+
- docker version v17.03+
- kubectl version v1.11.3+
- helm version 3.19+

Other useful binaries, such as kind, are versioned in the Go module in the 
`tools` folder (`tools/go.mod`), which Dependabot keeps up to date. These will 
be installed automatically when needed by the Makefile and are installed into 
the local `<root-project>/bin` folder. The minimum Go versions follow the `go` 
lines in `go.mod` and `tools/go.mod`. With the default `GOTOOLCHAIN=auto`, an 
older Go downloads the required version automatically.


### Creating the environment

Set up the following environment variables (this can be automated using [direnv](https://direnv.net/))

```bash
export CHANTICO_PERSISTENT_VOLUME_CLAIM_NAME="chantico-persistent-volume-claim"
export CHANTICO_DATA_PATH=".chantico-persistent-volume"
export CHANTICO_NAMESPACE="chantico"
export CHANTICO_WATCH_NAMESPACE="chantico" # optional, default is same as namespace
export CHANTICO_SNMP_EXPORTER_SERVICE_HOST="chantico-snmp.chantico.svc.cluster.local"
export CHANTICO_SNMP_EXPORTER_SERVICE_PORT="9116"
```

The controller will run locally on your computer. The controller will talk to a Kubernetes cluster (typically KinD) and other dependencies like a timeseries database. Everything will therefore run inside the Kubernetes cluster, except for the controller, when developing. A typical flow is:

```bash
make cluster-up         # start up the kind cluster
make cluster-configure  # configures the manifests in the kind cluster
make docker-pull-mocks  # pull the mock images
make cluster-mocks      # deploy the mock services
make run                # run the controller locally; this is blocking
```

Take into account that spinning up a Kubernetes cluster may take some time, and additionally having the pods to startup as well. Our experience is that it will take less than 1-2 minutes to setup.

You should now have access to:

- [Filebrowser](http://localhost:18888) - username and password are both `admin`
- [Prometheus](http://localhost:19090)
- [SNMP Exporter](http://localhost:19116)
- [VictoriaMetrics](http://localhost:18428)
- [Grafana](http://localhost:13000) - username and password are both `admin`

Grafana is provided by the `kube-prometheus-stack` dependency. Chantico's
dashboards and Prometheus/VictoriaMetrics datasources are provisioned through
its Grafana sidecars. The `chantico-grafana` Service is available on port
3000 (NodePort 13000 in the local environment).


#### Running a demo

After setting up the local development environment, you are ready to run the demo in [How to run the mock snmp device](how-to-run-the-mock-snmp-device.md).

#### Health alerts

`make cluster-configure` points the Alertmanager webhook of the health alerts at the controller on your computer. It uses the address of `host.docker.internal` as resolved by the kind node (Docker Desktop), or otherwise the gateway of the `kind` Docker network (e.g. `172.18.0.1`). Set `KIND_HOST_ADDRESS` to override this address. `make run` copies the webhook server certificates from the cluster to `.chantico-webhook-certs` and then listens for alerts on port 9443. Without the certificates, for example when `make cluster-configure` has not run yet, the controller logs an error for the alert webhook server and runs without it; restart `make run` to copy them again. Your firewall needs to allow connections from the `kind` network to port 9443.

To see a health condition change, apply a `PhysicalMeasurement` with an IP address that does not respond and wait a few minutes:

```bash
kubectl get physicalmeasurement <name> -n chantico -o jsonpath='{.status.conditions}'
```

The `EndpointReachable` condition becomes `False` with reason `AlertFiring`. Alertmanager is available with `kubectl port-forward -n chantico svc/alertmanager-operated 9093`.

### Removing the environment

To stop the environment we have the following commands:

```bash
make cluster-down   # stops the kind cluster, but keeps the data in the volume
make cluster-clean  # stops the kind cluster, and removes the data
```

### Documentation

The documentation should be kept up to date with the implementation. Running the documentation locally can be done via:

```bash
make docs-build   # generates and builds the files
make docs-serve   # calls docs-build, and then serves the documentation on localhost
make docs-test    # requires docs-serve to be running, runs link validation against localhost 
```

The Hugo theme and modules are Git submodules in `docs/hugo/modules`. `make docs-serve-only` fetches them, but `make docs-build`, `make docs-serve` and `make docs-test` do not, so on a fresh clone run `git submodule update --init` before these (shallow clones by default).
