# TNYlab distribution checklist

The supported starting point is the [hub source build](../readme.md). The public repository does not reproduce an existing Windows installation, its desktop wrapper, proxy or runtime state. Keep the [MIT license](../LICENSE) and [third-party notices](../THIRD-PARTY-NOTICES.md) together. Third-party components retain their own terms.

## Camera hub preview

[Camera CI](../.github/workflows/cameras.yml) builds Linux and Windows x64 hubs and runs synthetic playback checks on Linux. The two-week Actions artifacts are for testing. They contain no monitoring agent or personalized installer. The go2rtc companion is downloaded separately. Test the exact archive before promoting a download.

To reproduce the packaging step on Linux, start with a fresh Git checkout, Go as specified in go.mod, Node 24, npm and Python 3.12. Run from the repository root.

```sh
set -eu
npm ci --ignore-scripts --no-audit --no-fund --prefix internal/site
npm run build --prefix internal/site
mkdir -p build/cameras
for target in linux windows; do
  suffix=""
  if [ "$target" = windows ]; then suffix=".exe"; fi
  CGO_ENABLED=0 GOOS="$target" GOARCH=amd64 go build -tags no_self_update -trimpath -buildvcs=true -ldflags='-s -w' \
    -o "build/cameras/tnylab-$target-amd64$suffix" ./internal/cmd/hub
done
python3 supplemental/scripts/package-camera-preview.py
(cd build && sha256sum -c tnylab-cameras-preview.zip.sha256)
```

- The web build reads the package instances that contributed code to emitted Vite chunks and the CSS imports. Missing license texts stop the build. Reviewed exceptions use version-specific texts in `internal/site/package-notices`. Recheck embedded assets, grammars, themes, compiled libraries and any modified copies when updating dependencies. Open **Licenses** in the footer to inspect the web notices.
- The packager requires clean Git metadata on each binary, matches linked module versions and checksums to the target's Go source directories, and includes runtime, root and nested package notices. It compares the embedded frontend notices with the packaged copy. Only the listed templates and documentation are read from Git. Keep the source index, per-target notices and checksums with the preview.
- Review the full file list, generated texts, third-party marks and exact source obligations before distribution. A scanner or collected license file alone cannot establish all redistribution rights. Verify the source commit and checksums through a trusted channel. A local packaging run does not exercise every CI test.
- On a fresh Windows profile, follow the [trial guide](cameras-preview.md) with a different recorder address and channel layout. Test permissions, live playback, stop/logout cleanup and rollback. Check for preset addresses, settings, logs and credentials. Any generic setup helper must accept recorder address, port, camera count and channel mapping at setup, and ship its own source, build instructions and notices.

## Other distributions remain on hold

- **Upgrades and agents.** Native self-update and update checks are disabled, including untagged builds. The dashboard's optional agent commands, inherited shell and PowerShell scripts, non-camera Compose files and Helm defaults target upstream Beszel. Review them before use. The displayed Beszel version is a compatibility baseline. Identify TNYlab builds by commit until there is a tested fork-owned version and upgrade policy.
- **Windows monitoring agent.** GoReleaser excludes the Windows agent. Map the exact embedded smartctl executable to corresponding source, patches and build instructions, and satisfy its GPL source requirements. Inventory the restored LibreHardwareMonitor 0.9.6 helper and all DLLs and embedded PawnIO resources. Provide the applicable MPL and LGPL texts, covered sources and rebuild or replacement instructions. A runtime switch does not remove embedded material.
- **Registries and packages.** The inherited tag jobs do not publish for this fork. Helm checks only lint, render and package. Do not use inherited GoReleaser metadata as a TNYlab release recipe. Establish owned targets, maintainer details, component inventories and source routes per platform first. Review base image and OS packages for each image, including any separately mirrored companion.
- **Installed Windows suite.** Independently map each executable, service and proxy configuration to maintained source and clean build outputs before claiming the installed suite is reproducible.
