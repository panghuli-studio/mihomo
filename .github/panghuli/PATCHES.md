# Fork patches

Upstream base: `MetaCubeX/mihomo@Alpha`, pinned by `UPSTREAM`.

| Patch | Reason | Reference | Status |
| --- | --- | --- | --- |
| Refuse an empty `dialer-proxy` group | Prevent an implicit `COMPATIBLE` direct connection; defer embedded Tailscale startup until its upstream is ready | [Fork PR #5](https://github.com/panghuli-studio/mihomo/pull/5) | Fork only |
| Unconnected UDP listener destination | Pass a valid unspecified destination from the Tailscale adapter | [Upstream PR #3535](https://github.com/MetaCubeX/mihomo/pull/3535) | Upstream implementation; global fork patch removed |
| Disable core self-upgrade (`POST /upgrade` returns 403) | The upstream updater downloads MetaCubeX builds over this fork; versions are managed by `mihctl` | `hub/route/upgrade_panghuli.go` | Fork only |
| Disable API restart (`POST /restart` returns 403) | On Windows the re-spawn exits 0, so the service wrapper stops the service and nothing restarts it; use `mihctl stop` / `start` | `hub/route/restart_panghuli.go` | Fork only |
| `sing-tun` replaced by `panghuli-studio/sing-tun` | Windows TUN start could deadlock the whole core: the embedded wintun loader ran a Go callback under the loader lock | [panghuli-studio/sing-tun#1](https://github.com/panghuli-studio/sing-tun/pull/1), upstream [MetaCubeX/sing-tun#36](https://github.com/MetaCubeX/sing-tun/pull/36) | Fork only until upstream merges; then remove the `replace` |

Alpha packages are marked as prereleases and include the pinned upstream revision in their version. Consumers must pin an explicit version. Synchronize upstream through a merge PR into `dev`, retaining upstream ancestry.
