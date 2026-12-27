# MiCam

[![Build MiCam](https://github.com/ayush019z/mi-cam/actions/workflows/build.yml/badge.svg)](https://github.com/ayush019z/mi-cam/actions/workflows/build.yml)
[![Latest Release](https://img.shields.io/badge/release-v0.1.0-brightgreen.svg)](https://github.com/ayush019z/mi-cam/releases/latest)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A lightweight, **Xiaomi-only** local camera streaming & DID discovery server extracted from [`AlexxIT/go2rtc`](https://github.com/AlexxIT/go2rtc) (MIT License) with a redesigned web UI.

No 20 other camera brands, no YAML hunting for DIDs or regions — runs on an old Android phone via Termux, a Raspberry Pi, or Docker in one command.

![MiCam Xiaomi Login Wizard](docs/login.png)

## Downloads

Grab prebuilt binaries from the [latest release](https://github.com/ayush019z/mi-cam/releases/latest):

- **Windows (x64):** `micam-windows-amd64.exe`
- **Linux (x64):** `micam-linux-amd64`
- **Linux / Android Termux (ARM64):** `micam-linux-arm64`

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
Drop `micam-linux-arm64` from the [latest release](https://github.com/ayush019z/mi-cam/releases/latest) into `~/micam`, then run `~/start-micam.sh` and open **`http://127.0.0.1:1984`**.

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
- **All-Device DID, IP & Token Extractor** — toggle **Include non-camera devices** (or call `GET /api/xiaomi?id=<userID>&region=<region>&all=1`) to grab local `miIO` tokens, DIDs, and IPs for other Xiaomi devices like air fryers, fans, lights, plugs, and vacuums (masked in UI with one-click copy).
- **Account Management** — link/unlink Xiaomi accounts (`DELETE /api/xiaomi?id=<userID>`) directly from the UI.
- **Live Stream Status** — displays active codec/status (`Live` / `Standby`) per camera.
- **Full Local Streaming Pipeline** — MSE WebSocket, WebRTC, HLS, MJPEG, Snapshots, RTSP (`:8554`), and two-way audio.
- **Xiaomi MISS & Legacy Support** — keeps `pkg/xiaomi` (MISS/CS2, TUTK, and legacy protocols) + crypto intact.

## Credits & License
Based on [`AlexxIT/go2rtc`](https://github.com/AlexxIT/go2rtc) by Alexey (`AlexxIT`), licensed under the **MIT License**. See [LICENSE](LICENSE) for full copyright and license terms.

Built & customized by [@ayush019z](https://github.com/ayush019z).
