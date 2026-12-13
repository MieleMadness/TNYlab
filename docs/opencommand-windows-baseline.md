# Historical OpenCommand Windows baseline · December 11, 2026

This is the original loopback baseline for Beszel v0.21.2 carried over to TNYlab. It does not verify the current TNYlab revision. See the [TNYlab roadmap](roadmap.md) for the next checks.

Beszel v0.21.2 was built from source on Windows x64 using Go 1.27.3, Bun 1.4.5 and .NET SDK 9.0.321. TypeScript/Vite, the .NET Framework 4.8 sensor helper, the checksum-pinned smartctl generator and both Go targets completed. The upstream frontend build regenerated translation metadata in the disposable checkout. Vite emitted chunk-size and mixed-import warnings. No downstream application changes were used.

The loopback hub served HTML and its embedded JavaScript with HTTP 200. Edge rendered the embedded React first-run form. A disposable account and agent paired over loopback WebSocket and stored fresh one-minute telemetry in both sensor modes. No Docker, WSL, cloud account, service installation or LAN exposure was required. Test processes were stopped at the end.

| Measurement | Hub | Agent |
|---|---:|---:|
| Executable | 33.28 MiB | 14.11 MiB |
| Steady working set | 35.6–36.3 MiB | 32.6–34.5 MiB |
| Private memory | 64.4–65.0 MiB | 61.5–62.4 MiB |
| CPU over the sampled 20–60 s window | About 0.10–0.13% of one logical core | About 0.05–0.38% of one logical core |

Measurements use native Windows process counters under a light loopback workload. CPU is calculated from rounded cumulative CPU seconds. The figures exclude the browser and child process usage, including the LHM helper. They represent a short single-node test.

| Metric | Result on this Windows host |
|---|---|
| CPU and RAM | CPU utilization and memory utilization recorded with a standard user |
| Storage | System volume capacity and usage, read/write throughput and counters recorded |
| Networking | Nonzero traffic counters for two interfaces recorded |
| NVIDIA GPU | GeForce RTX 3060 utilization, VRAM, power and temperature recorded with the existing NVIDIA driver and nvidia-smi |
| GPU temperatures | Default sample 52 °C. With LHM enabled the agent also recorded GPU core and hotspot at 51 °C and 62 °C |
| CPU and motherboard temperatures | No readings in either standard-user run. The LHM path depends on hardware, driver access and potentially elevation. Elevated sensor sampling remains open |
| SMART, other GPUs and Linux | No verified runtime coverage in this Windows baseline |

Binary SHA-256 values

- Hub `082ab618088e4b857aae499a8ea65aa4b97c88382d41552532eb9ddcf8ce5f8b`
- Agent `60b18b3fbb9250e47e3b092ec5f2280316c5a211dd3fb6a2ee120703dbe939f5`
