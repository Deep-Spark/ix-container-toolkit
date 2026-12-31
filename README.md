# IluvatarCorex Container Toolkit

- [Introduction](#introduction)  
- [Building the IX Container Toolkit](#building-the-ix-container-toolkit)
- [Installing](#installing)
  - [Host package (`.run`)](#host-package-run)
  - [Containerized installer](#containerized-installer)
- [Configuring](#configuring)
  - [Configuring Docker](#configuring-docker)
  - [Configuring Containerd](#configuring-containerd)
  - [Configuring Crio](#configuring-crio)
  - [Enabling native CDI](#enabling-native-cdi)
- [CDI](#cdi)
  - [Generating a CDI specification](#generating-a-cdi-specification)
  - [Runtime modes](#runtime-modes)
  - [Three injection paths](#three-injection-paths)
- [Running Samples](#running-samples)
  - [Running a Sample Workload with Docker](#running-a-sample-workload-with-docker)
  - [Running a Sample Workload with Containerd/Crio(for kubernetes 1.22+)](#running-a-sample-workload-with-containerd/crio(for-kubernetes-1.22+))
  - [Running a Sample Workload with Podman](#running-a-sample-workload-with-podman)
- [License](#license)



## Introduction

The Iluvatar Container Toolkit allows users to build and run GPU accelerated containers. The toolkit includes three container runtime binaries (`ix-container-runtime`, `ix-container-runtime.cdi`, `ix-container-runtime.legacy`), a management CLI (`ix-ctk`), and CDI hooks (`ix-cdi-hook`).

Default runtime mode is `legacy`: devices are injected by editing the OCI spec (`IX_VISIBLE_DEVICES`). CDI is opt-in (`mode = cdi` or `jit-cdi`, plus engine `--cdi.enabled` for native consumers). See [CDI](#cdi).

## Building the IX Container Toolkit

```shell
make all
```

This will build the ix-container-runtime binaries (including `.cdi` and `.legacy`), ix-ctk, ix-cdi-hook, and ix-ctk-installer.

```shell
sudo make install
```

This will install `ix-container-runtime`, `ix-container-runtime.cdi`, `ix-container-runtime.legacy`, `ix-ctk`, and `ix-cdi-hook` to `/usr/local/bin` and `/etc/ix-container-runtime/config.toml` (same layout as the `.run` package). `ix-ctk-installer` is only shipped in the container image.

## Installing

There are two delivery channels. They share the same toolkit binaries (`ix-container-runtime` plus `.cdi`/`.legacy`, `ix-ctk`, `ix-cdi-hook`) but **must not be mixed on the same node**.

| Channel | Who | How | Install path |
|---------|-----|-----|----------------|
| `.run` package | Bare metal / VM | `sudo bash ix-container-toolkit-5.1.0.run` then `ix-ctk runtime configure` | `/usr/local/bin` + `/etc/ix-container-runtime/config.toml` |
| Installer image | GPU Operator (later) / containerized host install | `docker run ... ix-container-toolkit` | `/usr/local/iluvatar/toolkit` |

### Host package (`.run`)

The published host package is `ix-container-toolkit-5.1.0.run` (independent of the SDK `corex-toolkit-linux64-*.run`). After install, binaries are on `PATH` at `/usr/local/bin` and the default toolkit config is `/etc/ix-container-runtime/config.toml`. Continue with [Configuring](#configuring).

### Containerized installer

Build and tag the installer image (does **not** embed the `.run` file):

```shell
make image
# registry.iluvatar.com.cn/k8s/ix-container-toolkit:5.1.0-x86_64
```

The image entrypoint is `ix-ctk-installer`. It copies binaries to `$ROOT/toolkit` (default `/usr/local/iluvatar/toolkit`), writes `config.toml` there, configures docker/containerd/crio (containerd uses drop-in `/etc/containerd/conf.d/99-iluvatar.toml`), and restarts the runtime.

Example (containerd). Do not use this on a node that already installed the `.run` package:

```shell
docker run --rm --privileged --pid host --network host \
  -v /:/host \
  -v /run/containerd:/run/containerd \
  -v /etc/containerd:/etc/containerd \
  -v /usr/local/iluvatar:/usr/local/iluvatar \
  -v /usr/local/corex:/usr/local/corex:ro \
  -v /run/iluvatar:/run/iluvatar \
  -e RUNTIME=containerd \
  -e ROOT=/usr/local/iluvatar \
  -e HOST_ROOT_MOUNT=/host \
  registry.iluvatar.com.cn/k8s/ix-container-toolkit:5.1.0-x86_64 \
  --no-daemon
```

Omit `--no-daemon` to keep the container running; on SIGTERM the installer runs Cleanup:
RevertConfig + remove drop-in (or docker runtime entries) + restart the engine.
Cleanup never deletes `$ROOT/toolkit`. To wipe
host binaries after Cleanup, remove the directory manually, e.g. `rm -rf $ROOT/toolkit`.

Useful environment variables:

| Env | Default | Meaning |
|-----|---------|---------|
| `RUNTIME` | `docker` | `docker`, `containerd`, or `crio` |
| `ROOT` / `TOOLKIT_INSTALL_DIR` | `/usr/local/iluvatar` | Host install root; binaries go to `$ROOT/toolkit` |
| `HOST_ROOT_MOUNT` | `/host` | Host root for `systemctl` restart via chroot |
| `DRIVER_ROOT` | `/usr/local/corex` | Host CoreX driver root written into toolkit `config.toml` and used as the CDI spec target |
| `DRIVER_ROOT_CTR_PATH` | `/usr/local/corex` | Driver root as seen inside the installer container (discovery path; rewritten to `DRIVER_ROOT` in the CDI spec) |
| `DEV_ROOT` / `IX_DEV_ROOT` | (same as `DRIVER_ROOT`) | Host `/dev` root used as the CDI spec target |
| `DEV_ROOT_CTR_PATH` | (same as `DRIVER_ROOT_CTR_PATH`) | `/dev` root as seen inside the installer container |
| `NO_DAEMON` | false | Exit after setup (no cleanup) |
| `NO_RUNTIME_CONFIG` | false | Only copy binaries; do not edit the engine config |
| `CDI_ENABLED` | false | Also generate a management CDI spec under `/var/run/cdi` |
| `RUNTIME_RESTART_MODE` | engine default (`signal` for docker/containerd, `systemd` for crio) | `signal`, `systemd`, or `none` |
| `CONTAINERD_RUNTIME_CLASS` | `iluvatar` | Runtime class name written into the engine config |
| `IX_RUNTIME_SET_AS_DEFAULT` | false | If true, set the Iluvatar runtime as the engine default (`--set-as-default`) |

The engine `BinaryName` / runtime path always points at `$ROOT/toolkit` (never `/usr/local/bin` from the `.run` package). The installer registers three handlers that each wrap a distinct binary, all reading the same `$ROOT/toolkit/.config/ix-container-runtime/config.toml`:

| Handler | Binary | Mode |
|---------|--------|------|
| `iluvatar` | `ix-container-runtime` | From `config.toml` (`mode = "legacy"` by default) |
| `iluvatar-cdi` | `ix-container-runtime.cdi` | Forced `cdi` (`WithModeOverride`) |
| `iluvatar-legacy` | `ix-container-runtime.legacy` | Forced `legacy` (`WithModeOverride`) |

```shell
make all
make package
```
This produces `dist/ix-container-toolkit-<CHANGELOG>_<arch>.run` (requires `makeself`). Override with `ARCH=` / `DIST=` / `VERSION=`.

## Configuring

`runtime configure` registers the `iluvatar` runtime but does **not** set it as the engine default. Pass `--ix-set-as-default` only when you want that.

### Configuring Docker

1. Run the ix-ctk

```shell
sudo ix-ctk runtime configure --runtime docker
```

Run the `runtime configure --runtime docker` command will automatically add the configuration of `ix-container-runtime` to `/etc/docker/daemon.json`. The `.run` package already installs `/etc/ix-container-runtime/config.toml`; regenerate with `sudo ix-ctk config default -o /etc/ix-container-runtime/config.toml` if needed, then restart docker for the changes to take effect.

1. Restart docker service

```shell
sudo systemctl daemon-reload
sudo systemctl restart docker
```



### Configuring Containerd (for Kubernetes)

1. Run the ix-ctk

```shell
sudo ix-ctk runtime configure --runtime containerd
```

Run the `runtime configure --runtime containerd` command to write the `iluvatar` runtime to the drop-in file `/etc/containerd/conf.d/99-iluvatar.toml` and add `imports = ["/etc/containerd/conf.d/*.toml"]` to `/etc/containerd/config.toml` (containerd config schema v2+). The drop-in starts from a copy of the existing CRI plugin section so older containerd import merges (replace-by-key) do not drop `runc` or other CRI settings. containerd config schema v1 has no imports and is still updated in-place. CDI annotation allowlists are written on **that runtime only**:

- `container_annotations = ["cdi.k8s.io/*"]`
- `pod_annotations = ["cdi.k8s.io/*"]`

Use `--drop-in-config=""` to write the runtime into `--config` in-place (previous behavior). If `iluvatar` was already added to the main `config.toml`, remove that stanza after switching to drop-in files so the definition is not duplicated.

Before writing, `runtime configure` copies the main config file (`--config`) to `.iluvatar-backup-<timestamp>` unless `--skip-config-backup` is set (drop-in files are not backed up).

The `.run` package already installs `/etc/ix-container-runtime/config.toml`; regenerate with `sudo ix-ctk config default -o /etc/ix-container-runtime/config.toml` if needed, then restart containerd.

1. Restart containerd service

```shell
sudo systemctl daemon-reload
sudo systemctl restart containerd
```



### Configuring Crio (for Kubernetes)

1. Run the ix-ctk

```shell
sudo ix-ctk runtime configure --runtime crio
```

Run the `runtime configure --runtime crio` command to write the `iluvatar` runtime to `/etc/crio/crio.conf.d/99-iluvatar.toml` without rewriting `/etc/crio/crio.conf`. Use `--drop-in-config=""` to update `crio.conf` in-place. The `.run` package already installs `/etc/ix-container-runtime/config.toml`; regenerate with `sudo ix-ctk config default -o /etc/ix-container-runtime/config.toml` if needed, then restart crio for the changes to take effect.

1. Restart crio service

```shell
sudo systemctl daemon-reload
sudo systemctl restart crio
```



### Enabling native CDI

Native CDI (path A) requires a runtime that understands CDI specs under `/etc/cdi` and `/var/run/cdi`. Minimum versions and whether CDI is on by default:


| Runtime     | Minimum version | Default `true` |
| ----------- | --------------- | -------------- |
| containerd  | 1.7.0+          | 2.0+           |
| Docker      | 25.0+           | 28.3+          |
| CRI-O       | 1.24+           | 1.24+          |
| Podman      | 4.3.0+          | —              |


On versions that support CDI but do not default it on, `ix-ctk runtime configure --cdi.enabled` turns on the engine's native CDI support (complementary to `ix-container-runtime` `mode=cdi`):

- containerd: writes `enable_cdi = true` under the CRI plugin selected from `config.toml` `version`; with the default drop-in this lands in `99-iluvatar.toml`
- docker: writes `features.cdi = true` in `daemon.json`
- crio: ignored (CDI is already enabled where supported)

Configuring **containerd** also registers the `iluvatar` runtime. CDI annotation allowlists are written **only on that runtime** (not on `runc`):

- `container_annotations = ["cdi.k8s.io/*"]`
- `pod_annotations = ["cdi.k8s.io/*"]` (so Kubernetes pod annotations reach the OCI spec)

`--cdi.enabled` does **not** patch `runc`; native CDI with default runc uses `enable_cdi` and CRI `cdiDevices`.

CRI plugin path is chosen from `version` only (one plugin, no TOML probe):


| `version` | plugin                         |
| --------- | ------------------------------ |
| 1         | `cri`                          |
| 2         | `io.containerd.grpc.v1.cri`    |
| 3+        | `io.containerd.cri.v1.runtime` |


```shell
sudo ix-ctk runtime configure --runtime docker --cdi.enabled
sudo ix-ctk runtime configure --runtime containerd --cdi.enabled --config /etc/containerd/config.toml
```

Restart the engine after changing its config. This is what nerdctl `--device` / Kubernetes CDI annotations + default runc consume.

## CDI

Default `ix-container-runtime` mode is `legacy`: it keeps injecting devices by editing the OCI spec directly (`IX_VISIBLE_DEVICES`). CDI modes are opt-in for the default `iluvatar` handler via `config.toml`. The `iluvatar-cdi` and `iluvatar-legacy` handlers ignore that setting and pin `cdi` / `legacy` in-process.

### Generating a CDI specification

```shell
sudo ix-ctk cdi generate --output=/etc/cdi/ix.yaml
ix-ctk cdi list
```

The generated spec (`kind: iluvatar.com/gpu`) includes:

- per-GPU device nodes (`/dev/iluvatarN`) and a merged `all` device
- common edits: `/dev/itrctl`, `libixml.so*` / `libcuda.so*` / `ixsmi` bind-mounts, `create-symlinks` / `update-ldcache` hooks, `IX_VISIBLE_DEVICES=void`

Useful flags (also available as `IX_CTK_CDI_*` env vars):


| Flag                                     | Purpose                                                                                                                                   |
| ---------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- |
| `--format json|yaml`                     | Output format (filename extension also counts)                                                                                            |
| `--device-id`                            | Restrict to listed IDs (`all` by default; `none` emits no GPU devices)                                                                    |
| `--no-all-device`                        | Do not emit the merged `all` device                                                                                                       |
| `--driver-root` / `--dev-root`           | Discover libraries/tools / `/dev` from a non-default root                                                                                 |
| `--ix-cdi-hook-path` / `--ldconfig-path` | Hook and ldconfig binaries in the spec                                                                                                    |
| `--enable-hook` / `--disable-hook`       | `enable-cuda-compat` is **off by default**; pass `--enable-hook enable-cuda-compat` to turn it on. `--disable-hook all` skips every hook. |


`ix-ctk cdi transform root --from ... --to ...` rewrites host/container paths in an existing spec (useful when the toolkit runs in a container).

```shell
sudo ix-ctk cdi transform root --from /old/root --to / --input /etc/cdi/ix.yaml --output /etc/cdi/ix.yaml
```



### Runtime modes

In `/etc/ix-container-runtime/config.toml` (installed by the `.run` package / `make install`; regenerate with `sudo ix-ctk config default -o /etc/ix-container-runtime/config.toml`):

```toml
[ix-container-runtime]
mode = "legacy"   # default; optional: cdi | jit-cdi

[ix-container-runtime.modes.cdi]
default-kind = "iluvatar.com/gpu"
annotation-prefixes = ["cdi.k8s.io/"]
spec-dirs = ["/etc/cdi", "/var/run/cdi"]

# Device plugin `volume-mounts` strategy (host `/dev/null` → `/var/run/iluvatar-container-devices/<id>`):
#accept-ix-visible-devices-as-volume-mounts = false
#accept-ix-visible-devices-envvar-when-unprivileged = true
```


| mode      | Behavior                                                                                                                                                                                                                               |
| --------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `legacy`  | Existing graphics + driver OCI injection (`IX_VISIBLE_DEVICES`)                                                                                                                                                                        |
| `cdi`     | `CDI Cache.InjectDevices` from `spec-dirs`; does **not** also run graphics/driver                                                                                                                                                      |
| `jit-cdi` | In-memory `ixcdi.GetSpec` → ApplyEdits; kind `runtime.iluvatar.com/gpu`. `GetDeviceSpecsByID` resolves only the requested index/UUID (or `gpuN`); it does not discover every GPU and then filter. `all` still enumerates the full set. |


Device requests prefer `cdi.k8s.io/` annotations, then (if `accept-ix-visible-devices-as-volume-mounts = true`) sentinel mounts under `/var/run/iluvatar-container-devices/`, then `IX_VISIBLE_DEVICES`. Unprivileged containers ignore the env var when `accept-ix-visible-devices-envvar-when-unprivileged = false`. Unqualified names are prefixed with `iluvatar.com/gpu=` (or the jit-cdi kind).

### Three injection paths


| Path                   | Who injects                                | Typical command                                      | Needs `iluvatar` RuntimeClass       |
| ---------------------- | ------------------------------------------ | ---------------------------------------------------- | ----------------------------------- |
| **A** Native CDI       | containerd / Docker / Podman               | `ctr`/`nerdctl`/`podman --device iluvatar.com/gpu=0` | No (default runc + `--cdi.enabled`) |
| **B** Legacy (default) | `ix-container-runtime` graphics+driver     | `--runtime iluvatar -e IX_VISIBLE_DEVICES=0`         | Yes                                 |
| **C** Runtime CDI      | `ix-container-runtime` InjectDevices / JIT | `mode=cdi` or `jit-cdi` + annotation or env          | Yes                                 |


Kubernetes 1.31+ does **not** copy a manual Pod `cdi.k8s.io/`* annotation into CRI `cdiDevices`. Path A on K8s needs Device Plugin (`cdi-cri`) or DRA. 

## Running Samples



### Running a Sample Workload with Docker

After you install and configure the toolkit and install Iluvatar GPU Driver and SDK, you can verify your installation by running a sample workload.

```shell
sudo docker run -it --rm --runtime iluvatar -e IX_VISIBLE_DEVICES=0 corex:5.0.0 ixsmi
```

When `IX_VISIBLE_DEVICES` is set, host Driver UMD / management files are injected according to `IX_DRIVER_CAPABILITIES` (intersected with `supported-driver-capabilities` in config.toml). Default is `utility,compute,imex`:


| Capability | Host mounts (under `driver-root`, default `/usr/local/corex`) |
| ---------- | ------------------------------------------------------------- |
| `utility`  | `lib64/libixml.so*`, `bin/ixsmi`                              |
| `compute`  | `lib64/libcuda.so*`                                           |
| `imex`     | `lib64/libbmemlink_driver.so*`, `lib64/libimex_api.so*`, `lib64/libimex_client.so*`, `lib64/libimexd_runtime.so*` |


Your output should resemble the following output:

```shell
+-----------------------------------------------------------------------------+
|  IX-ML: 5.0.0       Driver Version: 5.0.0       CUDA Version: N/A           |
|-------------------------------+----------------------+----------------------|
| GPU  Name                     | Bus-Id               | Clock-SM  Clock-Mem  |
| Fan  Temp  Perf  Pwr:Usage/Cap|      Memory-Usage    | GPU-Util  Compute M. |
|===============================+======================+======================|
| 0    Iluvatar BI-V150S        | 00000000:8A:00.0     | 500MHz    1600MHz    |
| 0%   33C   P0    N/A / N/A    | 114MiB / 32768MiB    | 0%        Default    |
+-------------------------------+----------------------+----------------------+

+-----------------------------------------------------------------------------+
| Processes:                                                       GPU Memory |
|  GPU        PID      Process name                                Usage(MiB) |
|=============================================================================|
|  No running processes found                                                 |
+-----------------------------------------------------------------------------+
```



### Running a Sample Workload with Containerd/Crio(for kubernetes 1.22+)

After you install and configure the toolkit and install Iluvatar GPU Driver and SDK, you can verify your installation with Kubernetes.

**Legacy (path B, default** `mode`**):** `RuntimeClass=iluvatar` + `IX_VISIBLE_DEVICES`.

**CDI (path C, set** `mode = "cdi"` **on each GPU node):** same RuntimeClass plus a `cdi.k8s.io/gpu` annotation.

Example legacy Pod:

```yaml
apiVersion: node.k8s.io/v1
kind: RuntimeClass
metadata:
  name: iluvatar
handler: iluvatar
---
apiVersion: v1
kind: Pod
metadata:
  name: corex-example
spec:
  runtimeClassName: iluvatar
  containers:
  - name: corex-example
    image: docker.io/library/corex:5.0.0
    command: ["/usr/bin/ixsmi"]
    args: ["-l"]
    env:
    - name: IX_VISIBLE_DEVICES
      value: "0"
```

apply the yaml file to kubernetes cluster and see the logs:

```shell
kubectl apply -f corex-example.yaml
kubectl logs corex-example
```

Your output should resemble the following output:

```shell
+-----------------------------------------------------------------------------+
|  IX-ML: 5.0.0       Driver Version: 5.0.0       CUDA Version: N/A           |
|-------------------------------+----------------------+----------------------|
| GPU  Name                     | Bus-Id               | Clock-SM  Clock-Mem  |
| Fan  Temp  Perf  Pwr:Usage/Cap|      Memory-Usage    | GPU-Util  Compute M. |
|===============================+======================+======================|
| 0    Iluvatar BI-V150S        | 00000000:8A:00.0     | 500MHz    1600MHz    |
| 0%   33C   P0    N/A / N/A    | 114MiB / 32768MiB    | 0%        Default    |
+-------------------------------+----------------------+----------------------+

+-----------------------------------------------------------------------------+
| Processes:                                                       GPU Memory |
|  GPU        PID      Process name                                Usage(MiB) |
|=============================================================================|
|  No running processes found                                                 |
+-----------------------------------------------------------------------------+
```



### Running a Sample Workload with Podman

After you install and configure the toolkit (including generating a CDI specification) and install Iluvatar GPU Driver and SDK, you can verify your installation by running a sample workload.

1. Generate a CDI specification

```shell
$ sudo ix-ctk cdi generate --output=/etc/cdi/ix.yaml
$ ix-ctk cdi list
```

The spec now includes GPU device nodes plus driver libraries (`libixml.so*`, `libcuda.so*`), `ixsmi`, createContainer hooks (`create-symlinks`, `update-ldcache`), and `IX_VISIBLE_DEVICES=void`.

- The CDI file path is usually `/etc/cdi` or `/var/run/cdi`.
- Use `sudo` to ensure that the `/etc/cdi/ix.yaml` file can be created.
- If the `--output` parameter is not used, the output will be output to `stdout` by default.

`Example output:`

```shell
2024/11/07 03:11:56 Find GPU device count: 2
2024/11/07 03:11:56 Generated CDI spec with version 0.5.0
```

1. Test CDI with Podman (4.3.0+)

Podman can specify to use the GPU device defined in the CDI file with the `--device` parameter, the format is `iluvatar.com/gpu=device name`.  
Currently, the CDI file generated by ix-ctk contains three types of GPU device names: `index`, `UUID`, `all`.

```shell
$ podman run --rm --device iluvatar.com/gpu=0 localhost/corex:5.0.0 ixsmi
```

Your output should resemble the following output:

```shell
Timestamp    Thu Nov  7 03:23:57 2024
+-----------------------------------------------------------------------------+
|  IX-ML: 5.0.0       Driver Version: 5.0.0        CUDA Version: N/A           |
|-------------------------------+----------------------+----------------------|
| GPU  Name                     | Bus-Id               | Clock-SM  Clock-Mem  |
| Fan  Temp  Perf  Pwr:Usage/Cap|      Memory-Usage    | GPU-Util  Compute M. |
|===============================+======================+======================|
| 0    Iluvatar BI-V100         | 00000000:00:06.0     | 1500MHz   1200MHz    |
| 0%   35C   P0    56W / 250W   | 9MiB / 32768MiB      | 0%        Default    |
+-------------------------------+----------------------+----------------------+

+-----------------------------------------------------------------------------+
| Processes:                                                       GPU Memory |
|  GPU        PID      Process name                                Usage(MiB) |
|=============================================================================|
|  No running processes found                                                 |
+-----------------------------------------------------------------------------+
```



## License

Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd. This project has an Apache-2.0 license, as
found in the [LICENSE](LICENSE) file.