# trouvai11e/sing-box-zte

面向 **ZWRT（中兴 ZX279133 / ZX279132）** 与 **Prism** 的精简版 `sing-box` **Linux ARM64** 硬件加速内核仓库。  
独立维护，采用干净的独立 Git 历史（Contributors 仅保留仓库维护者与自动化机器人，完整保留 GPL-3.0 `LICENSE` 与上游归属声明），通过 `scripts/merge-upstream.sh`（`git merge-tree --merge-base`）在不引入上游提交历史的前提下实现真正的 3-way 合并，并叠加 **BTTL SEC 硬件加解密** 与 **NPU TUN v2** 补丁。

---

## 核心特性

- **硬件加速（继承自 `v62p7w24s9-pixel/sing-box-zte` Prism v3.0 补丁）**
  - ZTE ZX279133 / ZX279132 **BTTL SEC** 卸载：`crypto/tls`、`uTLS`、`Reality`、TLS 1.3 `KeyUpdate`、`VLESS Vision` direct release、`VMess`、`Shadowsocks / SS-2022`（`SUBMIT_BATCH(2k)` + Arena 零拷贝）
  - 非 `FEAT_AES` Cortex-A53 上优先协商 AES-GCM，充分发挥 SEC 硬件算力
  - 自适应 PD0 `kTLS + splice` 与无损 PD1 回退
  - NPU TUN v2（`system` 栈 + 安全 GSO）与公网直连流同步至 nftables 动态集合
  - Clash API 暴露 `/zxsec`（GET 遥测 / POST `/zxsec/reset`），兼容 `Zashboard` / `MetaCubeXD`
- **精简与低内存优化**
  - 编译 Tags：`with_quic,with_utls,with_clash_api,with_zxsec_slim,badlinkname,tfogo_checklinkname0`
  - 保留常用协议：VLESS / Reality / Vision、VMess、Shadowsocks、Trojan、Snell、ShadowTLS、AnyTLS、Hysteria2 / TUIC、HTTP / SOCKS / Mixed、TUN / Redirect / TProxy、uTLS、Clash API
  - 裁剪路由器不需要的臃肿模块：Tor、SSH outbound、WireGuard、Tailscale、gVisor、mDNS、gRPC API 等
  - **默认关闭 UPX**（释放未压缩 ELF 到 `.gz`），使内核按需分页到可回收的文件 Page Cache，在 512 MiB 路由上节省约 12–14 MiB 匿名内存
  - 自适应 `GOGC` / `GOMEMLIMIT`（128M→24MiB、256M→36MiB、512M→56MiB、1G→96MiB）

---

## 在 ZWRT Prism 中使用

在路由器 SSH 或 `uci-defaults` 中将 Prism 的 `sing-box` 更新源指向本仓库：

```sh
uci set prism.config.core_type='singbox'
uci set prism.config.ui_type='zashboard'
uci set prism.config.singbox_github_repo='trouvai11e/sing-box-zte'
uci commit prism
```

发布产物格式为 `sing-box-linux-arm64-<version>.gz` + `SHA256SUMS`，完全兼容 `luci-app-prism` 的资产自动匹配与 SHA-256 校验。

> **注意**：请勿在 Zashboard / MetaCubeXD 面板内点击「更新内核」（会下载无 BTTL SEC 硬件加速的普通版核心）。升级请使用 **LuCI → 服务 → Prism** 内的在线核心更新，或重编固件。

---

## 自动化工作流

| 工作流 | 职责 |
| :--- | :--- |
| [`.github/workflows/release-zxsec.yml`](.github/workflows/release-zxsec.yml) | 在 `main` push / PR / tag / 手动触发时运行 Go 1.26 `go vet` + `go test -race` + `TestZXSecSlim` + 静态 `linux/arm64`（无 UPX）构建与 ELF 校验；打 `v*` tag 或传 `inputs.tag` 时自动发布 GitHub Release |
| [`.github/workflows/upstream-sync.yml`](.github/workflows/upstream-sync.yml) | 每日（UTC `02:15`）及手动巡检三方上游：<br>1. **`SagerNet/sing-box`**：调用 `scripts/merge-upstream.sh` 在 `.github/upstream-state.json` 指定的稳定系列（当前 `1.14.x`）内执行无历史污染的 3-way `git merge-tree`（自动剥离上游 `.github/workflows/*`），跑完 Go 1.26 全套测试与 ARM64 交叉编译后以单个干净提交开 PR；有冲突则开追踪 Issue；遇到新次/大版本（如 `1.15.0`）仅开 Issue 提示先确认 Prism `prism-json.uc` 兼容性<br>2. **`v62p7w24s9-pixel/sing-box-zte`**：监控 `zte-zxsec` 新 commit 并开/更新 Issue<br>3. **`fxfall/ZWRT` (`next`)**：监控 `package/zte/zx-sec-ctl` 与 `package/fxfall/luci-app-prism` 变更并开/更新 Issue |

### 发布新版本

1. 合并上游同步 PR（Merge commit 或 Squash 均可，仓库不引入上游历史提交）。
2. 手动触发 **`Build & Release (Linux ARM64 ZXSEC Slim)`** 并填入 `tag`（如 `v1.14.12-zxsec.1`），或直接推送同名 tag。

---

## 归属与开源协议

- **上游项目**：[SagerNet/sing-box](https://github.com/SagerNet/sing-box)（`GPL-3.0-or-later`）
- **ZTE BTTL SEC / Prism v3.0 补丁参考与初始基线**：[v62p7w24s9-pixel/sing-box-zte](https://github.com/v62p7w24s9-pixel/sing-box-zte)
- **配套固件与 Prism 生态**：[fxfall/ZWRT](https://github.com/fxfall/ZWRT) / [trouvai11e/zwrt-g7615av5-build](https://github.com/trouvai11e/zwrt-g7615av5-build)

本仓库遵循上游 [`LICENSE`](LICENSE)（GNU General Public License v3.0 or later）：

```text
Copyright (C) 2022 by nekohasekai <contact-sagernet@sekai.icu>

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

In addition, no derivative work may use the name or imply association
with this application without prior consent.
```