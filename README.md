# AIStudio2API-minimal

Minimal, headless, Android/Termux-focused fork of **[Mag1cFall/AIStudio2API](https://github.com/Mag1cFall/AIStudio2API)** (MIT License, Copyright (c) 2026 Mag1cFall).

Built to keep the SpiderMonkey WAA proof engine and full multi-protocol Playground gateway while pruning desktop GUI/frontend bloat and hardening defaults against account-restriction pitfalls documented in upstream issues.

## What Was Pruned

- Removed `internal/desktop/` and desktop-only shell/updater files (`shell_desktop.go`, `update_desktop*.go`, `console_desktop*.go`, `update_hide*.go`).
- Dropped desktop dependencies from `go.mod` / `go.sum`: `github.com/wailsapp/wails/v3`, `github.com/godbus/dbus/v5`, `github.com/go-ole/go-ole`.
- Removed `web/` (4.2 MB Vue/Vite console source) and replaced embedded frontend with a minimal headless status stub (`internal/webui/dist/index.html`, no Node/npm required to build).
- Removed `docs/images/` (2.3 MB screenshots) and desktop packaging folders (`build/{darwin,windows,linux,delta}/`).
- Removed non-English translation tables (`de`, `fr`, `ja`, `ko`, `zh-TW`), keeping `en.json` (~850 KB saved).
- **Kept intact:** `internal/waa` (SpiderMonkey 159 + `dom.js` + `smhost.js` + `firefox159.json.gz` + log-normal `rhythm`), `internal/imagecodec/libwebp` (required by `internal/waa/realm.go` and Android `bcmp_android_arm64.c`), `fhttp`/`utls`, and full API endpoints.

## Safe Defaults & Upstream Issue Status

| Upstream Issue | Status in `AIStudio2API-minimal` |
| --- | --- |
| **[#449](https://github.com/Mag1cFall/AIStudio2API/issues/449)** (`AcceptTerms` stale `X-Goog-Ext-519733851-Bin` `field 6=0` -> `403 code 7`) | **Fixed.** `client.acceptTerms` now calls `RefreshLoggingContext` right after `AcceptTerms` succeeds (and `goWAARuntime.ProtocolHeaders` always emits the latest atomic `loggingExtension`). Covered by `TestAcceptTermsRefreshesLoggingContext`. |
| **[#147](https://github.com/Mag1cFall/AIStudio2API/issues/147)** (`-build` batch account restrictions) | **Mitigated by default.** `BUILD_CHAT_MODELS=false`, `UPSTREAM_CHANNELS=playground`. |
| **[#440](https://github.com/Mag1cFall/AIStudio2API/issues/440)** (`GOOGLE_SEARCH=true` drains 100/day quota without searching) | **Mitigated by default.** `GOOGLE_SEARCH=false`. |
| **[#379](https://github.com/Mag1cFall/AIStudio2API/issues/379)** (WAA DOM sandbox / rhythm variance) | Upstream closed `#379` on 2026-12-07 (4 items matched real Firefox 158 captures; log-normal `rhythm` sampling is already present in `v0.4.3`). |
| **Low-RAM mobile defaults** | `WARM_WORKER_LIMIT=1`, `MAX_ACTIVE_WORKERS=1`, `WARM_STARTUP_CONCURRENCY=1`, `LOG_FILE=false`, `LOG_MAX_TOTAL_MB=50`. |

## Quick Run (Termux / Android ARM64)

Download the `aistudio2api-minimal-android-arm64` artifact from GitHub Actions (or build via Go + Android NDK):

```bash
chmod +x aistudio2api-minimal
./aistudio2api-minimal -listen 127.0.0.1:2048 -auth ./auth
```

Check health: `curl -sS http://127.0.0.1:2048/health`

## License & Credits

MIT License — full credit to **[Mag1cFall/AIStudio2API](https://github.com/Mag1cFall/AIStudio2API)**. See [`LICENSE`](LICENSE).
