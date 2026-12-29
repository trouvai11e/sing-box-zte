# AGENTS.md

面向维护 `trouvai11e/sing-box-zte` 的 AI Agent 与人类协作者的项目约定、合并规则与发版清单。

---

## 1. 仓库定位与上游关系

- **独立公开仓库**：`trouvai11e/sing-box-zte`（非 GitHub Fork），默认分支 `main`。
- **干净独立历史**：`main` **不导入**上游 `SagerNet/sing-box` / `v62p7w24s9-pixel/sing-box-zte` 提交历史，确保 GitHub Contributors 列表仅包含仓库维护者与自动化机器人；上游 GPL-3.0 `LICENSE` 与 `README.md` 归属声明完整保留。
- **上游远端约定**（仅用于临时拉取树对象，勿将上游提交合并进 `main` 历史）：
  - `origin`: `https://github.com/trouvai11e/sing-box-zte.git`
  - `upstream`: `https://github.com/SagerNet/sing-box.git`（由 `scripts/merge-upstream.sh` 按需 `--depth=1` 拉取至私有 ref `refs/upstream-tags/*`）
  - `zte-ref`: `https://github.com/v62p7w24s9-pixel/sing-box-zte.git`（参考 ZTE 硬件加速补丁）
- **配套固件仓库**：`trouvai11e/zwrt-g7615av5-build`（ZTE ZXHN G7615AV5 / `fxfall/ZWRT` `next`）。
- **版本追踪轨道**：由 [`.github/upstream-state.json`](.github/upstream-state.json) 中的 `tracked_minor` 控制（当前 `"1.14"`），`sing_box_base` 记录当前已合并的上游 tag。在确认 `fxfall/ZWRT` `luci-app-prism`（`prism-json.uc`）适配新次版本前，**不要**自动跨次版本合并（如 `1.15.x`）。

---

## 2. 不可破坏的核心约定

1. **严禁污染 `main` 提交历史**
   - 升级 `SagerNet/sing-box` 必须通过 [`scripts/merge-upstream.sh`](scripts/merge-upstream.sh)（使用 `git merge-tree --write-tree --merge-base=<BASE_TREE>` 执行无历史污染的 3-way ORT 合并），将结果以**单个干净提交**合入分支。
   - **不要**执行 `git merge upstream/...` 将上千个上游历史提交合入 `main`。
2. **严禁引入上游 `.github/workflows/*`**
   - 本仓库只保留两个工作流：`release-zxsec.yml` 与 `upstream-sync.yml`。
   - `scripts/merge-upstream.sh` 会自动从 `BASE_TREE` 与 `TARGET_TREE` 中剥离 `.github/workflows` 并校验暂存区为空，避免 modify/delete 冲突以及 `GITHUB_TOKEN` 缺少 `workflows` scope 推送被拒。
3. **关键 ZTE ZXSEC 改动清单（解冲突时必须保留）**
   - `go.mod`: 保留 `zte/zx279133sec v0.0.0` 及 `replace zte/zx279133sec => ./third_party/go-zx279133-sec`。
   - `third_party/go-zx279133-sec/`: ZTE ZX279133 BTTL SEC SDK（含 `SUBMIT_BATCH(2k)`、Arena 零拷贝、NPU TUN v2）。
   - `common/zxsec/`: AEAD/TLS/kTLS/direct offload/memtune 适配层。
   - `box.go`: 保留 `router.AppendTracker(zxsec.NewDirectFlowTracker())`。
   - `common/dialer/default.go`: 保留 `zx279133sec.StampOuterConnForFlow(...)`。
   - `common/tls/`、`common/ktls/`: 保留硬件 AES-GCM 优先级与 kTLS+splice 自适应回退。
   - `experimental/clashapi/server.go`: 保留 `GET /zxsec` 与 `POST /zxsec/reset`。
   - `include/registry.go`、`include/extra_slim.go`、`include/extra_slim_test.go`: 保留 `with_zxsec_slim` 裁剪注册与 stub 错误提示。
   - `protocol/tun/inbound.go`: 保留 `shouldEnableLinuxTUNGSO(...)`。
   - `cmd/sing-box/cmd_api*.go`: 保留 `//go:build !with_zxsec_slim` 裁剪保护。
4. **构建参数与产物格式（兼容 `luci-app-prism`）**
   - `CGO_ENABLED=0 GOOS=linux GOARCH=arm64`
   - `SLIM_TAGS="with_quic,with_utls,with_clash_api,with_zxsec_slim,badlinkname,tfogo_checklinkname0"`
   - **默认关闭 UPX**，输出未压缩静态 ARM64 ELF 再用 `gzip -9 -n` 打包为 `sing-box-linux-arm64-<version>.gz`，同时发布 `SHA256SUMS`。
   - 不要更改资产命名格式，否则 `luci-app-prism` 的 `pick_arm64_asset_url` / `pick_sha256_asset_url` 会失配。
5. **Go 工具链要求**
   - `go.mod` 要求 Go `1.26.0`（`GOTOOLCHAIN=local` 在 CI 中锁定）。**不要**为了本地旧版 Go 降级 `go.mod`；本地可单独跑 `cd third_party/go-zx279133-sec && go test -race -count=1 ./...`（`go 1.21`），全量构建测试以 GitHub Actions CI 为准。
6. **状态文件同步**
   - 每次完成上游合并、搬运 `v62p7w24s9-pixel/sing-box-zte` 补丁、或核对 `fxfall/ZWRT` SEC/Prism 变更后，及时更新 `.github/upstream-state.json` 对应字段。

---

## 3. 手动合并与冲突处理流程

```bash
git pull --ff-only origin main
git checkout -B sync/sing-box-v1.14.x main
./scripts/merge-upstream.sh v1.14.x --apply-conflicts

# 解决剩余代码冲突并确认 .github/upstream-state.json 中 sing_box_base 已更新为 v1.14.x
git add -A
git commit -m "chore(upstream): upgrade sing-box to v1.14.x"
git push -u origin sync/sing-box-v1.14.x
gh pr create --base main --head sync/sing-box-v1.14.x --title "chore(upstream): upgrade sing-box to v1.14.x"
```

---

## 4. 发版前检查清单

- [ ] `release-zxsec.yml`（或 `upstream-sync.yml` 内置验证）全部通过：`third_party/go-zx279133-sec`、`common/zxsec`、`experimental/clashapi`、`TestZXSecSlim` 与静态 `linux/arm64` ELF 检查。
- [ ] PR 已合入 `main`（Merge commit 或 Squash 均可），确认未引入上游历史提交。
- [ ] 触发发版：`gh workflow run release-zxsec.yml -R trouvai11e/sing-box-zte --ref main -f tag=v1.14.x-zxsec.1 -f prerelease=false`。
- [ ] 检查 Release 资产：`sing-box-linux-arm64-1.14.x-zxsec.1.gz` + `SHA256SUMS`，且正式版 `isLatest=true`。
