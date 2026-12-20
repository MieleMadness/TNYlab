# go2rtc companion for TNYlab Cameras

This example runs **go2rtc 1.11.0-slim** alongside a native TNYlab hub on the same computer. It provides on-demand H.264 live viewing through the dashboard. It does not install Home Assistant, Frigate, recording, AI detection, GPU drivers, or a second router.

The complete [camera setup guide](../../../docs/cameras.md) covers Windows setup, native go2rtc, camera permissions, validation, and rollback.

## Files to prepare

Copy these templates to a private directory outside your Git checkout. Rename them as shown:

| Repository file | Private runtime file |
| --- | --- |
| `compose.yaml` | `compose.yaml` |
| `go2rtc.example.yaml` | `go2rtc.yaml` |
| `cameras.example.json` | `cameras.json` |
| `.env.example` | `.env` |

Set a unique go2rtc API password and replace every DVR placeholder in `.env` with a verified local RTSP URL. The sample has four channels. If you have fewer, remove unused entries from the compose environment, go2rtc streams, catalog, and `.env` together.

From that private directory:

```powershell
docker compose --env-file .env -f compose.yaml config --quiet
docker compose --env-file .env -f compose.yaml up -d
docker compose --env-file .env -f compose.yaml ps
```

Use `config --quiet`: plain `docker compose config` expands secrets into its output.

Start the TNYlab hub with:

- `TNYLAB_CAMERAS_CONFIG` set to the absolute path of `cameras.json`.
- `TNYLAB_GO2RTC_USERNAME` and `TNYLAB_GO2RTC_PASSWORD` matching `.env`.

Open **Cameras** in the authenticated TNYlab dashboard. The initial catalog is visible to TNYlab administrators only; add explicit user record IDs to individual `viewers` arrays to grant access. Restart the hub after editing the catalog.

## Network boundaries

Port 1984 is published only to this computer's loopback interface. No RTSP or WebRTC port is published. Video is served through TNYlab's existing authenticated connection. Do not change router forwarding or expose go2rtc's administration API for this feature.

If the hub also runs in Docker, use a common private Docker network, remove go2rtc's `ports` mapping, and set the catalog URL to `http://go2rtc:1984`. Mount the catalog into the hub and pass the two API credentials to the hub as well. Container loopback points to that container, not the Windows host.

## Resource allocation

The example sets a **256 MiB memory limit as an initial allocation**, not as a measured requirement. Check `docker stats --no-stream` with the dashboard closed, one camera open, then the complete grid. The slim image does not include FFmpeg; unsupported camera codecs produce a playback error rather than silently starting transcoding.

## Stop

```powershell
docker compose --env-file .env -f compose.yaml down
```

This stops the companion and removes its Compose network. It preserves the private configuration files and does not change the DVR's own recordings. Unset `TNYLAB_CAMERAS_CONFIG` and restart the hub to disable the camera module.
