# MiCam

A lightweight, **Xiaomi-only** local camera streaming & DID discovery server extracted from [`AlexxIT/go2rtc`](https://github.com/AlexxIT/go2rtc) (MIT License) with a redesigned web UI.

All non-Xiaomi camera providers (Hikvision, Dahua, Ring, HomeKit, Wyze, Tapo, Tuya, ONVIF, etc.) have been removed.

## Quick Setup (3 easy ways)

### Option 1: Docker (PC / Raspberry Pi / Server)
```bash
docker compose up -d
```
Open **`http://127.0.0.1:1984`**.

### Option 2: Android Phone (Termux)
```bash
bash scripts/setup-termux.sh
```
Drop the `micam-linux-arm64` binary from GitHub Actions into `~/micam`, then run `~/start-micam.sh` and open **`http://127.0.0.1:1984`**.

### Option 3: Build from source
```bash
go mod tidy
go build -o micam .
./micam
```

## Using MiCam
1. Open **`http://127.0.0.1:1984`**.
2. Go to **Xiaomi login** and sign in (complete Captcha / 2FA OTP if prompted).
3. Go to **Discover and DID**, leave **All regions (auto)** selected, and click **Find cameras**.
4. Click **Add camera** and switch to **Live cameras**.

## Features
- **Step-by-step Xiaomi Login Wizard** — Captcha + 2FA (`email` / `phone`) built into the UI.
- **Auto-scan All Regions** — scans `in`, `sg`, `cn`, `de`, `us`, `ru`, `tw`, `i2` in parallel and deduplicates cameras by DID.
- **Full Local Streaming Pipeline** — MSE WebSocket, WebRTC, HLS, MJPEG, Snapshots, RTSP (`:8554`), and two-way audio.
- **Xiaomi MISS & Legacy Support** — keeps `pkg/xiaomi` (MISS/CS2, TUTK, and legacy protocols) + crypto intact.

## Credits & License
Based on [`AlexxIT/go2rtc`](https://github.com/AlexxIT/go2rtc) by Alexey (`AlexxIT`), licensed under the **MIT License**. See [LICENSE](LICENSE) for full copyright and license terms.
