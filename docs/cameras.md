# TNYlab Cameras

TNYlab Cameras adds private, on-demand live video to the existing dashboard. A separate **go2rtc** service pulls local DVR/camera streams and repackages compatible H.264 video for the browser. Home Assistant is not required.

The initial integration uses **Media Source Extensions (MSE) over an authenticated WebSocket**. Both control messages and video pass through TNYlab. This avoids exposing a DVR port or arranging a separate WebRTC connection through Windows Docker networking.

## What this feature includes

- An authenticated camera page with named camera tiles, play/pause, retries, and fullscreen viewing.
- Camera access for TNYlab administrators and explicitly authorized users.
- On-demand playback: closing the view releases the relay connection. No stream preload is configured.
- An optional full-quality stream alias for a camera when the DVR offers separate profiles.
- Server-side go2rtc credentials and a narrow playback relay. DVR URLs stay outside browser responses.

This initial module is for **H.264 video**. It does not add recordings, event detection, talkback, audio transcoding, or a camera management application. Use a current browser with MediaSource or ManagedMediaSource support. A browser/codec error is not proof that the DVR is offline.

## Before connecting actual cameras

The Samsung model and RTSP paths discussed earlier have **not been verified against the installed DVR**. Do not assume that a similarly named manual or `/ch01/0` example applies to it.

1. Check the exact recorder model and its local streaming settings. Enable local RTSP only if supported, with authentication.
2. Use its manufacturer documentation or an observed configuration to obtain the local channel URLs. Prefer a separate camera-viewing account where the recorder supports one.
3. Test **one** URL in VLC on the home network. Verify that the stream is H.264, using VLC's codec information. Record the working channel/profile mapping privately.
4. Keep the existing router, subnet, Wi-Fi setup, and DVR recording settings. A working local Ethernet connection is sufficient; the new switch is not a prerequisite.
5. Give the recorder a stable DHCP reservation through the existing router configuration when arranging final deployment. This guide does not change router settings.

Use a lower-bitrate H.264 substream for the grid if one exists. A second main stream is optional. Do not change the DVR's recording profile merely to test dashboard playback.

## 1. Build the updated TNYlab hub on Windows

If you downloaded the prebuilt preview, follow its included `README.md` or the [preview instructions](cameras-preview.md) and skip this build step. The archive preserves the template and guide paths used below; launch `tnylab-windows-amd64.exe` from the archive in place of `build\tnylab.exe`.

Use the TNYlab revision containing this feature. The repository's `go.mod` currently requires Go 1.27.3 or newer. Bun is used for the frontend. Run from the repository root, not `C:\Windows\System32`.

```powershell
Push-Location .\internal\site
try {
    bun install --frozen-lockfile
    if ($LASTEXITCODE -ne 0) { throw "Frontend dependencies failed." }
    bun run build
    if ($LASTEXITCODE -ne 0) { throw "Frontend build failed." }
}
finally {
    Pop-Location
}
New-Item -ItemType Directory -Force .\build | Out-Null
go build -o .\build\tnylab.exe ./internal/cmd/hub
if ($LASTEXITCODE -ne 0) { throw "TNYlab hub build failed." }
```

This creates a separate build output. It does not replace a running installed executable. The installed Windows hub may contain local TNYlab changes absent from the public repository. Before actual deployment, identify its current source revision and local changes, integrate this feature into that checkout/build, and verify existing behavior. Do not blindly replace a customized installation with the preview binary.

Before deploying the reconciled build, stop the existing service/process using the current deployment procedure and back up its data directory. Preserve the existing data directory, listening address, agent configuration, and reverse proxy settings. Do not run two hubs against the same database directory.

## 2. Prepare private configuration

The examples are in [supplemental/docker/cameras](../supplemental/docker/cameras/README.md). Use a directory outside the repository for the completed files. The location below is an example for the account performing setup; it is not a claim about an existing installation.

Run this from the TNYlab repository root:

```powershell
$CameraSetupDir = Join-Path $env:LOCALAPPDATA "TNYlab\cameras"
New-Item -ItemType Directory -Force $CameraSetupDir | Out-Null
$CameraTemplates = Join-Path (Get-Location) "supplemental\docker\cameras"
$CameraFiles = @{
    "compose.yaml" = "compose.yaml"
    "go2rtc.example.yaml" = "go2rtc.yaml"
    "cameras.example.json" = "cameras.json"
    ".env.example" = ".env"
}
foreach ($SourceName in $CameraFiles.Keys) {
    $DestinationPath = Join-Path $CameraSetupDir $CameraFiles[$SourceName]
    if (Test-Path $DestinationPath) {
        throw "Setup file already exists; inspect it instead of overwriting: $DestinationPath"
    }
}
foreach ($SourceName in $CameraFiles.Keys) {
    Copy-Item (Join-Path $CameraTemplates $SourceName) (Join-Path $CameraSetupDir $CameraFiles[$SourceName])
}
notepad (Join-Path $CameraSetupDir ".env")
```

In `.env`:

- Set `TNYLAB_GO2RTC_USERNAME` to a dedicated API username, for example `tnylab`.
- Set `TNYLAB_GO2RTC_PASSWORD` to a unique random password from your password manager. For the simple import below, use a long password containing only letters and digits, with no quotes or spaces.
- Replace each entire `CAMERA_1_URL` through `CAMERA_4_URL` value with a local RTSP URL that has actually worked in your test.
- Percent-encode special characters in DVR URL usernames/passwords. This includes `$`, which otherwise has meaning in Compose interpolation.

The go2rtc API password and the DVR password are separate credentials. Do not reuse a public example password. Treat `.env` and the DVR configuration as private: do not commit them, paste them into chat, or include them in screenshots. The files are local configuration, not encrypted storage; rely on account/file permissions and keep backups private.

If there are fewer than four cameras, remove the unused entries consistently from `compose.yaml`'s environment, `go2rtc.yaml`'s streams, `cameras.json`, and `.env`. The supplied four-channel example intentionally requires all four URL variables.

## 3. Start the Docker companion

Docker Desktop must be running with Linux containers. In the private setup directory:

```powershell
Push-Location $CameraSetupDir
try {
    docker compose --env-file .env -f compose.yaml config --quiet
    if ($LASTEXITCODE -ne 0) { throw "Camera Compose configuration is incomplete." }
    docker compose --env-file .env -f compose.yaml up -d
    if ($LASTEXITCODE -ne 0) { throw "go2rtc did not start." }
    docker compose --env-file .env -f compose.yaml ps
}
finally {
    Pop-Location
}
```

`config --quiet` validates without printing expanded credentials. The container uses `alexxit/go2rtc:1.11.0-slim`, a read-only filesystem/config mount, a non-root user, and no privileged/GPU access. Its HTTP endpoint is bound only to **127.0.0.1:1984** on the host. Its general administration UI is not enabled by the allowed-path configuration. This is intentional.

Do not publish ports 554, 8554, or 8555, and do not forward 1984 through the router. The browser connects through the authenticated TNYlab service.

### If the hub also runs in Docker

The supplied Compose file is for a **native hub** and a Docker companion on the same computer. For two containers:

1. Put the updated TNYlab hub and go2rtc on the same private Docker bridge network.
2. Remove go2rtc's `ports` mapping; no host publication is necessary.
3. Set `go2rtc_url` in the catalog to `http://go2rtc:1984`.
4. Mount `cameras.json` read-only into the hub and set `TNYLAB_CAMERAS_CONFIG` to its **container path**.
5. Pass the same `TNYLAB_GO2RTC_USERNAME` and `TNYLAB_GO2RTC_PASSWORD` values to the hub container.

Do not use an unmodified upstream Beszel image: it does not include this TNYlab camera module. Build and deploy the TNYlab revision containing it using the existing image/deployment procedure.

## 4. Enable the module in the native hub

The camera catalog contains friendly names and go2rtc aliases, not DVR passwords:

```json
{
  "go2rtc_url": "http://127.0.0.1:1984",
  "cameras": [
    {
      "id": "camera_1",
      "name": "Camera 1",
      "location": "",
      "stream": "camera_1",
      "viewers": []
    }
  ]
}
```

Use `id` and stream aliases containing letters, digits, underscores, or hyphens. Each `stream` must match a key under `streams` in go2rtc's configuration. Keep the example names until you have confirmed which physical view each channel shows.

Set the following environment in the **hub process**, not just Docker:

```powershell
$env:TNYLAB_CAMERAS_CONFIG = Join-Path $CameraSetupDir "cameras.json"

# Load only the two API credentials. This is a deliberately limited parser
# for the unquoted, letters-and-digits values described above; it executes no text.
$CameraApiValues = @{}
foreach ($CameraEnvLine in Get-Content (Join-Path $CameraSetupDir ".env")) {
    if ($CameraEnvLine -match '^(TNYLAB_GO2RTC_USERNAME|TNYLAB_GO2RTC_PASSWORD)=([A-Za-z0-9]+)$') {
        $CameraApiValues[$Matches[1]] = $Matches[2]
    }
}
if (!$CameraApiValues["TNYLAB_GO2RTC_USERNAME"] -or !$CameraApiValues["TNYLAB_GO2RTC_PASSWORD"]) {
    throw "Set unquoted alphanumeric go2rtc API credentials in .env first."
}
foreach ($CameraEnvName in $CameraApiValues.Keys) {
    [Environment]::SetEnvironmentVariable($CameraEnvName, $CameraApiValues[$CameraEnvName], "Process")
}
```

Launch the new hub with the **same existing** data-directory and listening-address arguments used by the current installation. For a separate local trial with a fresh database, this concrete command avoids changing the installed hub:

```powershell
$CameraTrialDataDir = Join-Path $CameraSetupDir "trial-hub-data"
.\build\tnylab.exe serve --http 127.0.0.1:8091 --dir $CameraTrialDataDir
```

The trial has its own first-run account setup at `http://127.0.0.1:8091` and does not import existing users or telemetry. For the real installation, use its existing data directory and startup mechanism instead. If that mechanism is a scheduled task or Windows service, give **that process** these environment variables; variables set in a terminal do not update an already-running service.

The module loads the catalog at hub startup. Restart the hub to apply catalog changes or credential changes. Restart the go2rtc container after changing its configuration or environment.

If HTTPS terminates at a reverse proxy, set the hub's existing `APP_URL` (or `BESZEL_HUB_APP_URL`) to its actual external HTTPS address, including any subpath, for example `https://dashboard.example.com/tnylab/`. The camera relay validates the browser's exact origin against that trusted setting. It does not trust arbitrary forwarded-origin headers. Preserve WebSocket upgrades and configure proxy access logs to omit the query string on the camera stream endpoint; its `t` query value is a short-lived, single-use playback ticket.

### Camera permissions

Accounts in TNYlab's `users` collection with `role: "admin"` can view all configured cameras. Other authenticated users can view a camera only when its `viewers` array contains their exact user record ID. Email addresses, display names, and system IDs are not substitutes.

An empty `viewers` array means **administrators only**. A public dashboard or an existing system-sharing rule does not grant camera access. Start with the empty arrays and add access deliberately.

For a separate main-quality feed, add a second go2rtc alias such as `camera_1_main`, then set `"main_stream": "camera_1_main"` on the camera record. Use the same camera ID and permissions. A full-quality profile increases bandwidth and decoding work; it does not create a new recording.

## 5. Verify with the real DVR

1. Sign into the updated hub and open **Cameras**.
2. Start one camera. Confirm that its name matches the physical view and that a moving subject appears live.
3. Pause it, switch to another TNYlab page, and hide the browser tab. Confirm playback stops rather than continuing invisibly.
4. Test the full grid and fullscreen mode. If a main alias was supplied, test both profiles.
5. Sign out and confirm that the camera page cannot retrieve a fresh stream. Check a normal account without camera permissions as well.
6. Verify on the actual phone/browser used for viewing. Unsupported codec errors may require choosing H.264 on the DVR or a different existing substream.
7. Check the companion's resource usage with no viewer, one camera, and the full grid:

   ```powershell
   docker stats --no-stream
   ```

The 256 MiB Compose limit is an **initial resource allocation**, not a benchmark or a guarantee. Actual memory/CPU depend on bitrate, frame rate, consumers, and buffers. Docker Desktop's VM memory is separate. This slim configuration does not start FFmpeg or transcode. It has no additional recording storage; container logs are bounded to three 10 MiB files.

As a bandwidth example, four active 2 Mbps streams require roughly 8 Mbps from the DVR. Each full-grid viewer adds roughly another 8 Mbps of video delivery, plus protocol overhead. Browser decoding consumes resources on the viewing phone/PC as well.

The relay limits simultaneous playback and expires playback sessions; reconnects obtain fresh authorization. This helps avoid unlimited background connections. A connected stream does **not** certify that the DVR is recording successfully.

## Troubleshooting

| Symptom | Check |
| --- | --- |
| Cameras are not configured | The hub process has `TNYLAB_CAMERAS_CONFIG`, the file exists, JSON is valid, and the hub was restarted. |
| No cameras visible for a normal user | Add that exact user record ID to the intended camera's `viewers` array and restart the hub. |
| Stream service unavailable | The container is running, the API password matches on both sides, and `go2rtc_url` uses the correct host/container address. |
| Camera cannot play | Re-test the source URL locally in VLC, check credentials/channel profile, and confirm H.264 video. |
| Works on PC but not phone | Check MediaSource/ManagedMediaSource support and H.264 profile compatibility in the actual browser. |
| Dashboard works remotely but video fails | Set the hub's `APP_URL` to its actual external HTTPS URL and preserve WebSocket upgrades in the authenticated reverse proxy. Do not open the DVR or go2rtc ports as a workaround. |
| Repeated disconnects under load | Check Docker memory/CPU and viewer count; use lower-bitrate grid streams before increasing allocations. |

Do not post full RTSP URLs, expanded Compose output, or unsanitized stream-service logs in issue reports. Include a sanitized error, software versions, codec, and the affected browser instead.

## Native go2rtc option

Docker is optional. Download the Windows x64 binary from the [official go2rtc v1.11.0 release](https://github.com/AlexxIT/go2rtc/releases/tag/v1.11.0), verify it using release provenance/checksums where supplied, and extract it into a dedicated application directory.

Use the same private go2rtc configuration, but change `api.listen` to `127.0.0.1:1984` because the binary runs directly on the host. Keep `local_auth: true` and the allowlist. Do not run the Docker companion and native binary on the same port simultaneously.

Before starting the binary, provide all referenced `TNYLAB_GO2RTC_*` and `CAMERA_*_URL` environment values to its process through a private launcher or service configuration. The Docker `.env` file is **not automatically loaded by a native executable**. Alternatively, substitute the values in a private YAML file with correct YAML quoting and restrictive file permissions. Never place that completed file in Git.

Then run from the directory containing the downloaded executable:

```powershell
.\go2rtc.exe -config "$CameraSetupDir\go2rtc.yaml"
```

Set up automatic start only through the existing approved startup mechanism after one camera has worked. The camera module does not automatically download, install, or update the companion binary.

## Rollback

1. Stop playback and remove `TNYLAB_CAMERAS_CONFIG` from the hub's startup environment. Restart the hub. Its other monitoring features remain available.
2. In the private camera setup directory, run:

   ```powershell
   docker compose --env-file .env -f compose.yaml down
   ```

3. If using the native companion, stop that process/service instead.
4. Keep the private configuration for later reuse, or remove it according to your normal credential handling process. Do not delete the existing TNYlab data directory or DVR recordings.

The optional camera module introduces no camera database migration. For a whole-application rollback, retain the previous hub executable and use the existing backup/restore procedure.

## Implementation references

- [go2rtc Docker images](https://go2rtc.org/docker/): slim image contents and supported deployment formats.
- [go2rtc WebSocket API](https://go2rtc.org/internal/api/ws/): MSE negotiation and media delivery.
- [go2rtc HTTP API security settings](https://go2rtc.org/internal/api/): Basic authentication and local-auth behavior.
- [v1.11.0 MSE consumer lifecycle](https://github.com/AlexxIT/go2rtc/blob/v1.11.0/internal/mp4/ws.go): consumer cleanup when the WebSocket closes.
- [v1.11.0 API implementation](https://github.com/AlexxIT/go2rtc/blob/v1.11.0/internal/api/api.go): allowed-path support.

Deployment with Philip's actual DVR is a separate verification step. Source-code tests and a synthetic stream test cannot confirm its model, stream paths, credentials, physical camera views, or the network route to it.
