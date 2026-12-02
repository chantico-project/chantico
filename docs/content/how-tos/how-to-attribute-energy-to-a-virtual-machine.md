---
title: "How to attribute energy to a virtual machine"
weight: 80
menus:
  main:
    parent: howto
---

This guide describes one way to attribute a bare-metal server's measured energy
to the virtual machines (VMs) running on it. Alumet collects host and
cgroup-related measurements and exposes them in Prometheus format. Chantico
scrapes those metrics and uses a coefficient on each VM's relationship to its
host to calculate the VM's share.

This setup assumes that Chantico and Prometheus are already running, and that
the bare-metal server and its upstream energy measurement (for example, a PDU)
are represented in Chantico. For information about defining resources and
relationships, see the
[how to register data center resources](how-to-register-data-center-resources.md).

## Topology overview

The diagram shows an example hypervisor hosting two VMs. Alumet runs directly
on the hypervisor. The Bare Metal server receives power from two PDU sockets.

```kroki {_type=d2 _output=embed}
vars: {
  d2-config: {
    layout-engine: elk
  }
}

direction: right

socket1: "PDU Socket 1"
socket2: "PDU Socket 2"

baremetal: {
  label: "Bare Metal"
  style: {
    fill: "#FFF3E0"
    stroke: "#E69B00"
  }

  hypervisor: "Hypervisor" {
    style: {
      fill: "#FFE082"
      stroke: "#8D6E00"
    }
  }

  alumet: "Alumet Agent" {
    style: {
      fill: "#FFE082"
      stroke: "#8D6E00"
    }
  }
}

vm1: "Virtual Machine 1"
vm2: "Virtual Machine 2"

socket1 -> baremetal
socket2 -> baremetal
baremetal -> vm1
baremetal -> vm2
```

The two PDU sockets supply power to the bare-metal server. Alumet runs alongside
the hypervisor and collects the metrics used to attribute the server's energy
to its VMs.

## 1. Install Alumet to perform attribution

Install the Alumet agent on the bare-metal server alongside the hypervisor.
As of writing, this guide has been **tested with
[snapshot-20261130](https://github.com/alumet-dev/alumet/releases/tag/snapshot-20261130)**.
Use this pre-release because the latest stable release, v0.9.5, lacks
cgroup-to-perf integration. Download the package directly since the installation
script does not recognize snapshot filenames.

If upgrading, back up your existing configuration:

```sh
sudo cp -a /etc/alumet/alumet-config.toml /etc/alumet/alumet-config.toml.before-snapshot
```

On **Debian 13 amd64**, install the snapshot:

```sh
curl --fail --location --remote-name \
  'https://github.com/alumet-dev/alumet/releases/download/snapshot-20261130/alumet-agent_0.9.5+20261130.git1803a65-1_amd64_debian_13.deb'

sudo apt install ./alumet-agent_0.9.5+20261130.git1803a65-1_amd64_debian_13.deb
```

For other systems, choose the matching release asset and see the
[Alumet installation guide](https://alumet-dev.github.io/user-book/start/install.html).
Accepting the maintainer's configuration replaces your custom settings.
Apply the snapshot-compatible configuration below before starting Alumet.

## 2. Configure Alumet

The example enables Alumet's Prometheus exporter, cgroups, performance events,
and procfs plugins for kernel, memory, network, and process metrics. **Enable
the exporter** so Chantico's Prometheus instance can scrape its endpoint. The
endpoint must be reachable from the cluster.

Configure Alumet so it can observe the host's cgroups and collect the metrics
needed for attribution. If you run Alumet in a container, ensure it has the
required access to the host's cgroups and performance events; an isolated
container will not observe the host's VM processes.

For a package-based installation, use
`/etc/alumet/alumet-config.toml` as the configuration file. Back up any existing
configuration before replacing its contents with the following example:

```toml
# Tested for compatibility with Alumet snapshot-20261130.
[plugins.prometheus-exporter]
host = "0.0.0.0"
prefix = ""
suffix = "_alumet"
port = 9091
add_attributes_to_labels = true

[plugins.cgroups]
poll_interval = "5s"
disable_sources = false

[plugins.perf]
poll_interval = "1s"
flush_interval = "5s"
events = [
    "REF_CPU_CYCLES",
]
add_source_in_pause_state = false
multiplexing_auto_scale = true
cgroup_counting = "native"

[plugins.procfs.kernel]
enabled = true
poll_interval = "5s"

[plugins.procfs.memory]
enabled = true
poll_interval = "5s"
metrics = [
    "MemTotal",
    "MemFree",
    "MemAvailable",
    "Cached",
    "SwapCached",
    "Active",
    "Inactive",
    "Mapped",
]

[plugins.procfs.network]
enabled = true
poll_interval = "5s"

[plugins.procfs.processes]
enabled = true
refresh_interval = "2s"
strategy = "watcher"

[[plugins.procfs.processes.groups]]
exe_regex = ""
poll_interval = "2s"
flush_interval = "4s"
memory_mode = "quick"

[plugins.procfs.processes.events]
poll_interval = "1s"
flush_interval = "4s"
memory_mode = "quick"
```

Start or restart Alumet using the method for your installation so it loads the
configuration. For a Debian or Ubuntu systemd service, follow the steps below.

### Configure Alumet as a service on Debian or Ubuntu

For a system-wide package installation,
configure the packaged systemd service to use the configuration file above.
Use a systemd override rather than editing
`/usr/lib/systemd/system/alumet.service` directly, since package upgrades can
overwrite that file.

1. Open an override file:

   ```sh
   sudo systemctl edit alumet.service
   ```

2. Add the following settings and save the file. The empty `ExecStart=` line
   clears the packaged command before defining its replacement:

```ini
[Service]
ExecStart=
ExecStart=/usr/bin/alumet-agent --config /etc/alumet/alumet-config.toml
```

3. Reload the service configuration, enable startup at boot, and restart Alumet
   to apply the configuration. `restart` also starts the service if it is stopped:

   ```sh
   sudo systemctl daemon-reload
   sudo systemctl enable alumet.service
   sudo systemctl restart alumet.service
   sudo systemctl status alumet.service
   ```

   If the service fails to start, inspect its logs:

   ```sh
   sudo journalctl -u alumet.service -n 50 --no-pager
   ```

### Verify the exporter

On the hypervisor, check that the Prometheus exporter responds:

```sh
curl --fail http://localhost:9091/metrics
```

Use the port you configured if it differs from `9091`. The exporter must also be
reachable from Chantico's Prometheus pod. If the bare-metal server is not
directly reachable from the cluster, arrange network access before adding the
scrape target.

## 3. Add the Alumet exporter as a measurement target

Create a `PhysicalMeasurement` that points to the hypervisor's Alumet exporter.
Set `spec.ip` to an address and port reachable from Prometheus:

```yaml
# physicalmeasurement-bm-01.yaml
apiVersion: chantico-project.github.io/v1alpha1
kind: PhysicalMeasurement
metadata:
  name: physicalmeasurement-bm-01
  namespace: chantico
spec:
  type: prometheus-exporter
  ip: 192.0.2.10:9091
```

Apply the manifest:

```sh
kubectl apply -f physicalmeasurement-bm-01.yaml
```

Chantico adds this target to Prometheus's exporter scrape configuration. Check
that it is ready and that Prometheus can scrape it:

```sh
kubectl describe -n chantico physicalmeasurement physicalmeasurement-bm-01
```

In Prometheus, open **Status > Targets** and confirm the target is `UP`. You
can also query a metric shown by the Alumet endpoint to confirm its series and
labels are available.

## 4. Add VM resources and attribution coefficients

Create a `DataCenterResource` for each VM and set the bare-metal resource as
its parent. Use a coefficient query that selects the series for that VM and
returns its share of the host's energy.

The repository includes a basic Proxmox 9 Alumet template in
[proxmox_alumet_vm_attribution_basic.yaml](https://github.com/chantico-project/chantico/blob/main/config/samples/attribution-templates/proxmox_alumet_vm_attribution_basic.yaml).
It uses `cpu_percent_alumet_ratio` and expects `resourceName` to match the
bare-metal host's `PhysicalMeasurement` name and `vmid` to match the VM's 
ID in Proxmox. Apply it from the repository root:

```sh
kubectl apply -n chantico -f config/samples/attribution-templates/proxmox_alumet_vm_attribution_basic.yaml
```

If you use a different hypervisor, metric, or label scheme, create your own
ConfigMap template with a query that returns a coefficient between 0 and 1.
The coefficient represents the proportion of the bare-metal server's energy
attributable to the VM. Change the ConfigMap name in the VM resource to match
your own:

```yaml
# datacenterresource-bm-01-vm-120.yaml
apiVersion: chantico-project.github.io/v1alpha1
kind: DataCenterResource
metadata:
  name: datacenterresource-bm-01-vm-120
  namespace: chantico
spec:
  type: vm
  parents:
    - name: datacenterresource-bm-01
      coefficientFrom:
        valueFrom:
          configMapKeyRef:
            name: proxmox9-alumet-energy-attribution-coefficient-template
            key: template
        templateParameters:
          - name: resourceName
            value: physicalmeasurement-bm-01
          - name: vmid
            value: "120"
```

Replace `datacenterresource-bm-01` with the name of the existing
bare-metal `DataCenterResource`, and set the VM identifier to match the
ID assigned to that VM by your hypervisor. Under the hood, the Proxmox
template uses this ID to select Alumet metrics for the VM's cgroup, where
Linux accounts for the VM's resource usage. Repeat the VM resource with each
VM's ID. The ConfigMap and resources must be in the same namespace.

Apply the manifest and check the resource status:

```sh
kubectl apply -f datacenterresource-bm-01-vm-120.yaml
kubectl describe -n chantico datacenterresource datacenterresource-bm-01-vm-120
```

Confirm the coefficient expression returns the intended series in Prometheus.
If it returns no series, check the metric name, VM ID and corresponding cgroup
selector, labels, and that the Alumet exporter is being scraped. A coefficient
is evaluated for the VM's edge to its parent, so ensure the parent resource is
the host whose energy is being apportioned.
