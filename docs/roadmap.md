# TNYlab roadmap

TNYlab is the active Beszel-based monitoring project formerly called OpenCommand. The original [OpenCommand issues](https://github.com/MieleMadness/OpenCommand/issues) and [project board](https://github.com/users/MieleMadness/projects/27) hold the individual cards, discussion and acceptance evidence. GitHub Issues is currently disabled in TNYlab, so keep those cards in place and use this page as the canonical index. A checked historical item is not a claim of current TNYlab acceptance.

## OpenCommand carryover

- [x] Native Beszel baseline on Windows ([OpenCommand #6](https://github.com/MieleMadness/OpenCommand/issues/6)) — historical v0.21.2 baseline, not TNYlab acceptance.
- [ ] Private Windows hub and agent deployment ([OpenCommand #7](https://github.com/MieleMadness/OpenCommand/issues/7))
- [ ] Standalone Windows installer and service lifecycle ([OpenCommand #8](https://github.com/MieleMadness/OpenCommand/issues/8))
- [ ] Windows hardware inventory and RAM capacity ([OpenCommand #9](https://github.com/MieleMadness/OpenCommand/issues/9))
- [ ] Windows physical storage, drive letters and shares ([OpenCommand #10](https://github.com/MieleMadness/OpenCommand/issues/10))
- [ ] Plan opt-in network discovery and topology ([OpenCommand #11](https://github.com/MieleMadness/OpenCommand/issues/11))
- [ ] Windows service and port inventory with application health ([OpenCommand #12](https://github.com/MieleMadness/OpenCommand/issues/12))
- [ ] Backup restoration evidence and migration history ([OpenCommand #13](https://github.com/MieleMadness/OpenCommand/issues/13))
- [ ] Ollama and Windows GPU monitoring ([OpenCommand #14](https://github.com/MieleMadness/OpenCommand/issues/14))
- [ ] GitHub and Windows development project inventory ([OpenCommand #15](https://github.com/MieleMadness/OpenCommand/issues/15))
- [ ] Read-only REST and MCP access ([OpenCommand #16](https://github.com/MieleMadness/OpenCommand/issues/16))
- [ ] Evaluate the embedded UI and a Windows desktop wrapper ([OpenCommand #17](https://github.com/MieleMadness/OpenCommand/issues/17))
- [ ] Validate optional Windows temperatures and disk SMART ([OpenCommand #18](https://github.com/MieleMadness/OpenCommand/issues/18))

## Camera dashboard

The camera module is merged and verified with synthetic video. It is not yet deployed to the home dashboard, and the installed DVR's model, channel URLs, and H.264 profiles still need confirmation. See the [setup guide](cameras.md) and [prebuilt preview instructions](cameras-preview.md).

- [x] Optional authenticated camera page and dashboard widget, with on-demand H.264 playback, pause, fullscreen, retries, and an optional main-quality profile.
- [x] Server-side go2rtc credentials, single-use playback tickets, explicit per-camera viewer permissions, bounded connections, and cleanup when playback stops.
- [x] Docker and native companion examples pinned to go2rtc 1.11.0, with private configuration and loopback-only publication for a native hub.
- [x] Synthetic four-feed RTSP → go2rtc → TNYlab relay verification, including decoded video, authorization checks, main-profile playback, and consumer cleanup. Actual DVR acceptance remains a separate deployment step.
- [x] Pass [real-browser synthetic playback checks](https://github.com/MieleMadness/TNYlab/actions/runs/50676204265): four concurrent feeds, quality switching, snapshots, phone-width labels, offscreen cleanup, home/widget navigation, and logout. Headless Chrome did not expose background-tab visibility; lifecycle unit tests cover hidden/foreground behavior.
- [ ] Validate the Windows preview and Docker companion on the target computer, then confirm the actual DVR feeds and resource use.
- [ ] Reconcile this feature with the installed hub's local TNYlab changes, back up the existing hub, deploy through its current startup mechanism, and accept playback and permissions on the devices used at home.

## Windows next steps

1. Pin a TNYlab revision and validate a native Windows x64 build in an isolated checkout. Inspect that revision's Makefile, Go module and frontend scripts rather than assuming the older tool versions or build order still apply.
2. Run a loopback-only hub/agent smoke test with disposable state. Record which UI and telemetry checks pass. Validate installed service, multi-node pairing, per-account drive/share access, SMART and optional sensors separately.
3. Reconcile downstream Windows work against TNYlab without overwriting newer Beszel behavior. Keep unpublished recovery source, generated translation files, binaries and personal configuration out of the public branch until reviewed and explicitly approved for publication.

## History and scope

OpenCommand's committed history from the pinned Beszel baseline had no downstream application source changes; it added project documentation and maintenance files. Preserve the [original source history](https://github.com/MieleMadness/OpenCommand/tree/85bc39121697d2b34160b8b20815890f53a20e9c) and the [historical Windows baseline](opencommand-windows-baseline.md). The [historical build notes](https://github.com/MieleMadness/OpenCommand/blob/85bc39121697d2b34160b8b20815890f53a20e9c/docs/opencommand/development.md) describe Beszel v0.21.2, not current TNYlab. Upstream Beszel attribution and license are retained. This consolidation does not rename binaries, change deployments, or replace a local checkout.
