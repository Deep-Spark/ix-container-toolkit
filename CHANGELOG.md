# IluvatarCorex Container Toolkit Changelog

## v5.1.0

- [ix-ctk] containerd drop-in base now copies the full CRI plugin section from the source config, so import merge-by-key on containerd before 2.1 does not drop `runc` / other CRI settings.
- [ix-ctk] `runtime configure` backs up the main engine config (`--config`) to `.iluvatar-backup-<timestamp>` before writing (not drop-in files; use `--skip-config-backup` to disable). `ix-ctk-installer` backs up the top-level config before flush.
- [installer] `--set-as-default` / `IX_RUNTIME_SET_AS_DEFAULT` defaults to `false` (iluvatar is not the engine default unless explicitly enabled).
- [installer] Document and test that Cleanup only reverts runtime config (drop-in / docker entries) and never deletes `$ROOT/toolkit`.
- [ix-container-runtime] Honor device-plugin `volume-mounts` via `accept-ix-visible-devices-as-volume-mounts` (read `/dev/null` mounts under `/var/run/iluvatar-container-devices/`). `accept-ix-visible-devices-envvar-when-unprivileged` (default true) controls whether unprivileged containers may request devices through `IX_VISIBLE_DEVICES`.
- [installer] When `CDI_ENABLED` is set, rewrite container-visible driver/`/dev` roots in the generated spec to host paths (`DRIVER_ROOT` / `DEV_ROOT`).
- [installer] Ship three runtime binaries (`ix-container-runtime`, `.cdi`, `.legacy`). The default handler reads `config.toml`; `.cdi`/`.legacy` pin mode in-process. The installer image wraps all three against one `config.toml` (no `config.cdi.toml` / `config.legacy.toml`).
- [installer] The `.run` package and `make install` write `/etc/ix-container-runtime/config.toml` (`mode = legacy`).
- [installer] Add `ix-ctk-installer` and `make image` for containerized host install (`$ROOT/toolkit`, default `/usr/local/iluvatar/toolkit`). The `.run` package (`ix-container-toolkit-5.1.0.run` → `/usr/local/bin`) is unchanged and must not be mixed with the installer image on the same node.
- [ix-ctk] `runtime configure` writes containerd/CRI-O settings to drop-in files by default (`/etc/containerd/conf.d/99-iluvatar.toml`, `/etc/crio/crio.conf.d/99-iluvatar.toml`). containerd v2+ also adds `imports` on the main config. Docker is unchanged. `--drop-in-config=""` restores in-place writes.
- [ix-ctk] `cdi generate` writes a full spec: per-GPU nodes, merged `all`, `/dev/itrctl`, `libixml`/`libcuda`/`ixsmi` mounts, `create-symlinks`/`update-ldcache` hooks, `IX_VISIBLE_DEVICES=void`. Flags: `--format`, `--device-id`, `--no-all-device`, `--driver-root`/`--dev-root`, `--enable-hook`/`--disable-hook` (`enable-cuda-compat` off by default), `IX_CTK_CDI_*`.
- [ix-ctk] Add `cdi list` and `cdi transform root`.
- [ix-ctk] `runtime configure --cdi.enabled` sets containerd `enable_cdi` / docker `features.cdi`; `--config` selects the engine config file. crio ignores the flag.
- [ix-container-runtime] Config `mode = legacy|cdi|jit-cdi`. `cdi` uses Cache.InjectDevices from spec-dirs; `jit-cdi` uses in-memory `ixcdi.GetSpec` (`runtime.iluvatar.com/gpu`). CDI modes do not also run graphics/driver injection. Device requests prefer `cdi.k8s.io/` annotations over `IX_VISIBLE_DEVICES`.
- [pkg/ixcdi] Shared discovery with `internal/discover` (mounts, hooks, ldconfig, symlinks, envvar). Engine config helpers live under `pkg/config/engine`.
- [ix-ctk] `runtime configure` for containerd writes CDI annotation allowlists (`cdi.k8s.io/*`) on the `iluvatar` runtime as `container_annotations` and `pod_annotations`. `--cdi.enabled` only sets `enable_cdi` (does not patch `runc`).
- [ix-ctk] Repeated `runtime configure` no longer duplicates CDI annotation allowlists: `iluvatar` is reseeded from `runc`  and extra patterns are unique-prepended.
- [ix-ctk] containerd CRI plugin is selected from `config.toml` `version` only (v1 `cri`, v2 `io.containerd.grpc.v1.cri`, v3+ `io.containerd.cri.v1.runtime`).



## v1.1.0

- [ix-container-runtime] Mount `/dev/itrctl` for driver 4.4.0 compatibility.
- [ix-container-runtime] Added support for CoreX SDK mounting and its configuration toggle.
- [ix-container-runtime] Added support for the containerd v2 configuration format.



## v1.0.0

- [ix-ctk] Support configure docker, containerd and cri-o runtime
- [ix-ctk] Support generate CDI
- [ix-container-runtime] Support mount GPU devices using `IX_VISIBLE_DEVICES` environment variable

