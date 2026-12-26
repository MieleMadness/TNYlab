# TNYlab

TNYlab is a self-hosted monitoring dashboard forked from [Beszel](https://github.com/henrygd/beszel). The hub stores metrics, serves the dashboard and manages alerts. An agent on each monitored host reports system and container statistics. TNYlab adds an optional camera page and dashboard widget for live H.264 video.

**Start from source.** This repository does not offer a TNYlab release, installer or supported container image. The [Beszel quick start](https://beszel.dev/guide/getting-started), upstream images and inherited installation scripts install Beszel. They do not include the TNYlab camera module.

## Build and run the hub

Use a clean checkout on Linux x86-64 with Go 1.27.3 (see [go.mod](go.mod)), Node.js 24 and npm. Run these commands from the repository root. The Go binary embeds the web interface, so build the frontend first.

```sh
npm ci --ignore-scripts --no-audit --no-fund --prefix internal/site
npm run build --prefix internal/site
mkdir -p build
CGO_ENABLED=0 go build -tags no_self_update -trimpath -o build/tnylab ./internal/cmd/hub
./build/tnylab serve --http=127.0.0.1:8090 --dir="$HOME/.local/share/tnylab-trial"
```

Open [the local dashboard](http://127.0.0.1:8090) and create the first account. The hub listens on this computer only. Use a fresh, private trial directory and stop the hub with Ctrl+C. Run the same command with the same directory to resume. A new hub has no monitored hosts until you connect an agent.

Self-updates and upstream release checks are disabled by default, even with `CHECK_UPDATES=true`. The build command keeps the `no_self_update` tag explicit. To upgrade, back up the data directory, build the intended TNYlab revision and stop the old hub before switching binaries. Never start two hubs against one data directory.

## Optional live cameras

The [camera setup guide](docs/cameras.md) covers a Windows hub, a private go2rtc companion, Docker and native configuration, and rollback. Cameras stay disabled until the hub receives a catalog. Only administrators and explicitly authorized users can view a camera. Keep recorder credentials on the server and all completed configuration outside the checkout.

Four live streams have worked in one private installation. Verify your recorder's stream paths and codecs separately. The module does not provide DVR archive playback or export.

## Project history and security

TNYlab was formerly called [OpenCommand](https://github.com/MieleMadness/OpenCommand). The [roadmap](docs/roadmap.md) tracks development and links to the original issues. The [Windows baseline](docs/opencommand-windows-baseline.md) describes earlier work. Some names, including the Go module path and environment variables, retain Beszel conventions for compatibility.

See [SECURITY.md](SECURITY.md) for private reporting and guidance on what to redact before sharing diagnostics.

## License and attribution

TNYlab retains Beszel's [MIT license and copyright notice](LICENSE) (© 2024 henrygd). See the [third-party notices](THIRD-PARTY-NOTICES.md) and [release checklist](docs/public-release.md). Windows agent distribution still requires verification of the exact sources, licenses and redistribution requirements for smartctl, LibreHardwareMonitor and PawnIO.
