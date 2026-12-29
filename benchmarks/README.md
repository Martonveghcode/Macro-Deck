# Reproducing the Windows measurements

Run these commands from the project root in a normal interactive Windows x64 session with a desktop unlocked. Keep Spotify closed for comparable idle data. Close other copies of Macro Deck before using the default ports. Install the build and test dependencies from the main README.

```powershell
python -m pip install -r benchmarks/requirements.txt
.\scripts\build.ps1
.\web\node_modules\.bin\playwright.cmd install chromium
.\scripts\test.ps1
.\scripts\profile.ps1
.\scripts\benchmark.ps1
```

The benchmark script compiles a separate `work/MacroDeckBench.exe` with the `decktools` build tag to enable the traffic counters. The Python scripts use Windows process counters, Arial fonts and local Chromium. The full command replaces files in `benchmarks/raw-v2` and `reports/Macro-Deck-v2.pdf`. Archive a previous run before rerunning. The output describes the supplied reference profile and validation run. Repeat the checks and review the narrative if you change the hardware, release, deck, port, tests or sampling plan.

Use `-Smoke` for two short checks under `work`. The defaults use 600 seconds without a browser, 1,200 seconds with the dashboard, and a 5-second interval. Use `-AloneSeconds`, `-ConnectedSeconds` and `-Interval` to change those values in whole seconds. Durations must be multiples of the interval. Use at least 60 seconds for each phase when comparing the first and last 12 measurements. Additional action and recovery runs take about six minutes. Run only one measurement suite at a time.

The listener counters measure loopback traffic. If Home Assistant is configured, its separate connection does not contribute to listener byte counts. Record its state alongside the benchmark conditions.

## Files and methods

| File in raw-v2 | What it records |
| --- | --- |
| `environment.json` | Windows version, hardware, Python and browser versions, settings, listener readiness, executable size and SHA-256. |
| `idle.csv` | A single Go process from startup through two idle phases. A new baseline is taken at browser connection. |
| `startup.csv` | Twelve fresh process launches, first successful authenticated health call and graceful exit. OS caches are left intact. |
| `active.csv` | Process samples during 1,501 dry-run activations with Chromium at a target 50/s, then 41 launches each at a target 4/s for direct and shell execution. Separate processes isolate the three phases. |
| `latency.csv` | One row per timed action. `health_ms` is an independent GET immediately before the POST. `ack_ms` is through the HTTP 202 response. `running_ms` and `completion_ms` measure to arrival of the two SSE states. `marker_ms` includes the probe's own startup and marker detection for live tests. |
| `actions.json` | Release fingerprint for matching the command and idle data. |
| `reconnect.csv` | 1,000 sequential stream opens, snapshot reads and disconnects. Measurements follow each group of 100 and a final 15-second cooldown. |
| `recovery.csv` | Ten batches of 300 short streams plus one action stream and 1,500 simulations. The final three minutes sample recovery every 15 seconds. |
| `profile.txt`, `cpu-top.txt`, `heap-top.txt` | A separate in-process Go benchmark with the client, loopback server and an SSE consumer. CPU and total sampled allocation hotspots include both client and server. Raw pprof data remains in `work`. |
| `../reports/viewports-v2.csv` (project reports folder) | Dimensions, aspect ratio, touch target size, grid rows and columns, and clipping checks. |

Workloads run sequentially and share the PC with other processes. Small differences in scheduler timing, antivirus scans, Windows file caches and browser versions are expected.

## Interpretation

- Counters come from Windows through psutil. `uss` is the unique resident working set, `private` is the private commit charge and `rss` is total working set. All three are bytes. MB is decimal. GiB is binary. Browser values aggregate the dedicated Chromium process tree, excluding Node, Python and any existing desktop browser. Shared pages make summed RSS unsuitable for estimating incremental RAM.
- The backend exports goroutines, byte counts and request counts on its test-only standard input/output channel. The sampler issues `stats` once per interval. This adds a sleeping input reader and a small observation cost, with no HTTP sampling or application log writes. Byte counters include HTTP headers and chunking. These are loopback listener counters. They exclude the separate Home Assistant connection, TCP/IP overhead, retransmits and unrelated traffic. The first connected sample already includes initial dashboard loading. There are no keepalive messages in the event stream.
- CPU is the change in user plus kernel time divided by measured wall time and the logical processor count, multiplied by 100. The report weights by actual interval. First rows have zero interval and serve as baselines. Very small CPU deltas can round to zero. Disappearing browser processes can lead to slight undercounts. Peaks are sampled interval means. No peak is an instantaneous maximum.
- Timestamps use local time with offset. Durations, deadlines and latencies use a monotonic performance counter. Raw latencies include Python client overhead. Percentiles use nearest rank. Browser rendering and finger-to-screen delay are outside HTTP timings. Idle browser measurements use headless Chromium and will differ from an interactive browser with extensions.
- The live configuration is newly created in `work` with exactly one action pointing to `tests/sandbox/probe.exe`. The probe writes only `probe.done` in that directory. The caller checks this file about every millisecond and removes it. Native launch success alone does not prove that a target program finished initialization. No imported macro is requested in live mode.
- Rebuild the PDF alone with `python benchmarks/report.py`. It checks build fingerprints and rejects incomplete idle and recovery data. Recreate it before changing the binary. The chart renderer uses Arial from Windows and ReportLab.
