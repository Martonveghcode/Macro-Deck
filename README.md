# Macro Deck for Windows

Macro Deck is a local, touchscreen-first dashboard. The Go executable contains the Svelte interface, a dry-run copy of the Main deck, and the Win32 and Windows Runtime adapters. It runs as a normal user on Windows x64. No Node installation, Spotify account setup, helper service, database, or administrator access is required to start it.

## Start and stop

1. Double-click **outputs/MacroDeck.exe** for the embedded, always-dry-run deck. To use the editable [deck JSON](config/deck.json), double-click **Launch.cmd** in the project root instead. Both ship with dry run enabled.
2. Keep the console open. The app opens the private link in your default browser. If necessary, copy the full link from the console, including the fragment following `#`. The app requests `http://127.0.0.1:8765`. It tries **8766** if the default is occupied. ClockR was using 8765 during testing. The console identifies the address actually in use.
3. Tap any populated button. An amber **Dry run** badge means actions are simulated, including media commands. A check confirms the simulation. Tap a running button again to request cancellation. Red feedback marks failures. Check the console for diagnostics.
4. Press **Ctrl+C** in the console to stop the server. Closing only the tab leaves the server running. Each launch creates a new key. Use the new link after restarting.

Use `scripts\launch.ps1 -NoOpen` for manual navigation or pass a different trusted JSON file through `-Config`. The executable understands `-config PATH` and `-open=false`. The key grants control of the current session. Keep the console link private.

## Enable real actions deliberately

Close the app, review every action, then edit **config/deck.json** and change `"live": false` to `"live": true`. Save and run **Launch.cmd**. Check for **LIVE** in the console. Restore `false` and restart to resume simulation. Double-clicking the standalone executable always uses a dry-run copy. Changes take effect on restart.

Web addresses open through their Windows association. An executable starts directly with its parent folder as working directory and no supplied arguments. A file uses the associated open verb, which can run code for some file types. Only configure trusted local paths. Success means Windows accepted the launch. The app does not force focus, wait for a website to load or kill a launched program when an action times out.

For a text button, **switch to a different target window immediately after tapping**. Keep it focused and release Shift, Ctrl, Alt and both Windows keys. After a stable 300 ms interval the app sends one Unicode input batch. Tabs and line breaks send Tab and Enter. A secure desktop, missing foreground window or higher-integrity target can block input. Delivery can be partial. Avoid storing secrets in JSON. Do not retry a timed-out launch until you have checked whether it ran.

Spotify metadata comes from Windows Global System Media Transport Controls. Open the desktop client and start a track so that Windows advertises a session. Previous, toggle and next target Spotify alone. No session leaves the buttons disabled. Dry run still displays real metadata when available.

## Physical preview

Use the ruler button in the header. Hold a physical ruler to the screen and adjust the line to **50 mm**. Choose **Apply preview**. Macro Deck calculates the width of an 8.7-inch diagonal at 67:40 from your measured pixels per millimetre. The calibration is stored for that browser origin. Repeat it after changing monitor, zoom or scaling. If the preview cannot fit, a warning appears and the deck shrinks to fit. Enlarge the window or use fullscreen for a true-size preview. Use **Fit window** to return. The target is landscape. The frontend measures the available viewport and aligns its local clock to minute boundaries.

## Customize the layout

The schema is version 1. `profile` names the active deck. `slots` contains 16 IDs in row-major order. Each empty string reserves a place. Move an ID to change position. A macro can appear at most once. Remove a macro from `macros` if it should no longer be addressable by ID. An unassigned registry entry can still be requested by authenticated clients.

Add an object to the `macros` array and put its ID in one slot. For example, this is a local reference document button.

```json
{
  "id": "notes",
  "label": "Notes",
  "icon": "folder",
  "color": "#78e1c4",
  "action": { "type": "file", "value": "C:\\Example\\Notes.txt" }
}
```

- IDs start with a lowercase ASCII letter and contain up to 40 lowercase letters, digits or hyphens. Keep IDs stable when renaming labels. Labels and the profile name allow up to 24 characters. Short labels work best.
- `website` accepts absolute HTTP or HTTPS addresses. `file` and `executable` accept absolute local drive paths. Direct executable targets must end in `.exe`. `text` uses the focus guard described above. Values are capped at 8,192 UTF-16 units.
- Icons include `mail`, `file-text`, `sheet`, `presentation`, `graduation-cap`, `brain`, `code-xml`, `orbit`, `play`, `chess-knight`, `keyboard`, `chart`, `folder`, `globe`, `app` and `text`. Colors use six hexadecimal digits following `#`. To add an icon, extend the Go allowlist and named imports in `web/src/App.svelte`, then rebuild.
- `port` allows 1024 through 65535. Automatic fallback applies only to 8765. `workers` allows 1 through 8 concurrent actions. `timeoutMs` allows 100 through 30000 ms. Defaults are three actions and five seconds.
- Save UTF-8 JSON. Invalid startup settings stop the launch. The dashboard has no configuration write endpoint.

## KeyWeft import

The source was **KeyWeft-20261225T140950.357Z.json**, version 1, active profile **Main**, index 1. The matching local [KeyWeft repository](https://github.com/Martonveghcode/KeyWeft) was inspected at revision `5129bc4`, including `src/config.rs`, `launch.rs`, `runtime.rs` and `import.rs`. The importer reads native KeyWeft backup JSON, not a Razer export. It ignores lighting and hardware configuration. It does not need KeyWeft to be running.

| Main row | Standard scan IDs and assignments |
| --- | --- |
| 1 | 337 Gmail, 75 Docs, 77 Sheets, 76 Slides |
| 2 | 327 Classroom, 83 Anki, 73 GitHub, 72 Zen Browser |
| 3 | 339 YouTube, 79 Chess.com, 70 Monkeytype, 284 Finance |
| 4 | Four empty slots |

The sole Hypershift entry opens Google Tasks, outside this phase. The importer also leaves out personal text, lighting scripts and unrelated shortcuts. Each selected value is copied verbatim, including account paths, query strings and URL fragments. No full backup is copied into the repository. The chosen values are included in the executable. Treat the build and deck as personal files.

To reimport, edit `MainSelection` in `internal/keyweft/import.go` if the bindings have changed. A pick with `Shifted: true` reads Hypershift. Run the following from the root with Go on PATH.

```powershell
go run ./cmd/importdeck "C:\path\to\backup.json" "config\candidate.local.json"
.\scripts\launch.ps1 -Config "config\candidate.local.json"
```

The importer creates a new file in dry run and refuses to overwrite an existing file. Review the result before replacing your deck. Keep the original backup outside this project.

## Architecture and trust boundary

| Package | Responsibility |
| --- | --- |
| `cmd/macrodeck`, `assets.go` | Assemble dependencies, embed static files and defaults, open the paired tab, handle shutdown and console diagnostics. |
| `internal/config`, `internal/keyweft` | Validate settings and typed actions, project safe button metadata, import selected backup bindings. |
| `internal/server` | Standard Go HTTP routing, loopback binding, origin checks, authentication, deadlines, asset caching and connection byte counts. |
| `internal/state` | Serialize state changes and SSE subscriptions under one lock. Share one encoded delta between subscribers. |
| `internal/macros` | Resolve stable IDs, bound concurrency, prevent same-ID overlap, assign run numbers and handle cancellation. |
| `internal/windows` | Check interactive desktop, call ShellExecuteExW, CreateProcessW and SendInput, release handles. |
| `internal/media` | Manage a WinRT MTA thread, asynchronous COM delegates, Spotify matching and event subscriptions. |
| `web/src` | Svelte 5, TypeScript, named Lucide icons, native CSS variables, viewport calibration and reconnect logic. |

Only IPv4 loopback is bound. A per-process random bearer key reaches the frontend in the URL fragment. The tab removes the fragment and keeps the key in session storage. Authenticated fetch reads a one-line JSON SSE stream, allowing an Authorization header without cookies shared across local ports. The public HTML carries no action targets. Browser requests with a foreign host, origin or fetch site are rejected. There is no CORS grant. API calls accept no body, command, path parameter for a target, or query string.

| Request | Behavior |
| --- | --- |
| `GET /api/events` | Fresh snapshot followed by sequenced media and result changes. |
| `GET /api/health` | Authenticated readiness check for tests. The UI never polls it. |
| `POST /api/run/{id}` | 202 and a run number, 404 for an unknown ID or 429 when busy. Media IDs are `media:previous`, `media:toggle`, `media:next`. |
| `DELETE /api/run/{id}/{run}` | Cancel a specific in-flight run. Returns 204 or 404. |

There are at most 16 event subscriptions and 32 queued events per subscription. A stalled reader is dropped and reconnects with a fresh snapshot. The client also resynchronizes after a sequence gap. The engine retains the worker slot for an uninterruptible native call until it returns, even if its deadline has already been reported. Console logging uses Go's standard structured logger. The optional `-stdio` mode accepts only `stats` and `stop` on standard input for local measurements.

This phase assumes a trusted Windows account, local configuration and browser. It provides no protection from other code already controlling that account. LAN access is disabled. A future LAN listener needs separate device pairing, TLS, per-device permissions, revocation and rate controls. No firewall, startup, scheduled task, service or registry changes are made.

## Build, test and measure

The release is Windows amd64. This build used Go 1.27.5, Node 22.15.0, npm 10.9.2, Svelte 5.63.0, TypeScript 5.9.3 and Vite 8.4.6. A portable Go toolchain in `work/go/bin` is used when present. Otherwise scripts find `go.exe` on PATH. The toolchain and browser automation packages are development tools. The release runs independently.

```powershell
.\scripts\build.ps1
.\scripts\dev.ps1
.\scripts\test.ps1 -Backup "C:\path\to\backup.json"
.\scripts\profile.ps1
.\scripts\benchmark.ps1
```

- Build uses `npm ci`, checks Svelte and TypeScript, builds assets and compiles Go with CGO disabled. Stop the release before replacing it. The source embeds `web/dist`, so build the frontend before manual `go test ./...` on a fresh checkout. The development launcher watches frontend files and forces dry run. Refresh after a frontend rebuild. Stop with Ctrl+C.
- Tests use Playwright Chromium. On a fresh machine, run `web\node_modules\.bin\playwright.cmd install chromium` after building. The optional backup argument adds a read-only comparison. Tests create a project-local marker program in `tests/sandbox`. No selected action is invoked live. For race detection use `-Race` with a compatible Windows C compiler. The test script enables CGO temporarily and detects the project-local LLVM-MinGW toolchain in `work` when present. It restores the environment after testing.
- The [measurement procedure](benchmarks/README.md) describes the raw CSV files and report. Install its Python dependencies for benchmarks only. `-Smoke` runs short checks in `work`. A full run writes new measurements to `benchmarks/raw` and generates [the performance report](reports/Macro-Deck.pdf). Archive previous measurements before a new full run.
- Third-party notices are in [THIRD-PARTY-NOTICES.txt](THIRD-PARTY-NOTICES.txt). Keep them with redistributed copies and review personal configuration before sharing a build.

## Implementation references

The HTTP and embedding boundaries use Go's [net/http](https://pkg.go.dev/net/http) and [embed](https://pkg.go.dev/embed). Microsoft documents the [Windows media session manager](https://learn.microsoft.com/en-us/uwp/api/windows.media.control.globalsystemmediatransportcontrolssessionmanager), [ShellExecuteExW](https://learn.microsoft.com/en-us/windows/win32/api/shellapi/nf-shellapi-shellexecuteexw), [CreateProcessW](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-createprocessw) and [SendInput](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-sendinput). The WinRT method order and delegate identifiers were checked against Windows SDK 10.0.26100.0 headers. Frontend references include [Svelte lifecycle hooks](https://svelte.dev/docs/svelte/lifecycle-hooks) and [Vite production builds](https://vite.dev/guide/build).

