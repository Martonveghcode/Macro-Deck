# Macro Deck for Windows

Turn a touchscreen, spare monitor, or paired Echo Show into a control panel for your Windows PC. Launch apps, run shortcuts, control Spotify and Home Assistant, and keep calendars, tasks, and system meters on the tabs where you need them.

[Download the latest Windows x64 release](https://github.com/Martonveghcode/Macro-Deck/releases/latest)

![A customized Macro Deck dashboard with app shortcuts, tabs, volume controls and Spotify artwork](docs/dashboard.png)

The screenshot shows a customized deck. A fresh install starts with [twelve example website buttons](config/deck.json). You can move and resize buttons, choose a background, and add widgets in Settings.

## Install or update

1. Download the Windows x64 ZIP from **Releases**. Extract the entire ZIP into a folder you can keep. The app runs under your Windows account without Node, Go, or an installer.
2. Keep `backgrounds`, `icons` and `THIRD-PARTY-NOTICES.txt` beside `MacroDeck.exe`. If you want a desktop shortcut, create one pointing to the EXE in that folder.
3. To update, choose **Exit Macro Deck** from the tray and extract the release into the same folder. Windows keeps your saved deck and connections in `%LOCALAPPDATA%\MacroDeck`. Leave that folder in place.

The EXE includes the dashboard, editor and default deck. It reads the matching background files on demand and checks each file against the build's SHA-256 manifest. If they are missing, the deck can still open with a plain background. Restore the matching folder and reload to use the effects again. Photos and slideshow folders stay where you selected them.

## Start and stop

1. Double-click **MacroDeck.exe**. For a build from source, [Launch.cmd](Launch.cmd) starts `outputs/MacroDeck.exe`. The app starts in the Windows notification area. Click its four-square icon to open the dashboard. Launching the default app again also opens the dashboard. Right-click for settings, the profile folder or exit. For drag-and-drop editing, open Settings from the dashboard.
2. New decks start with **live actions enabled**. A saved profile keeps its previous mode. Use **Settings → General** to change it. Green feedback confirms a simulation or successful request, red indicates failure. Tap a running button again to request cancellation.
3. Choose **Home** for lighting and curtain controls. Choose **Main** to return. The sliders icon opens **Settings**.
4. To stop the backend, choose **Exit Macro Deck** from the tray. Closing a browser tab keeps the tray app running. Use the tray to reopen the dashboard after a restart. Each launch creates a fresh private key.

The PC editor listens on 127.0.0.1. New decks and imports use port 8768 and try 8769 if 8768 is busy. Existing profiles keep their saved port. Run `scripts\launch.ps1 -Open` for an immediate dashboard or pass `-Config` and a trusted JSON file. The executable accepts `-config PATH` and `-open=true`. Use `-tray=false` for a headless process. It prints a private dashboard link and exits when its redirected input pipe closes.

## ClockR timer buttons

Open ClockR on its default local port 8765. In **Settings → Widgets → Add ClockR**, choose one action per widget. Duplicate the button or add more to build a row. Each button has its own label, icon, colors, size and position. Save changes and enable live actions to control timers.

- **Start** starts a timer with the selected project or resumes the paused timer.
- **Pause** pauses the current timer.
- **Stop** freezes a manual timer and opens ClockR's Save time dialog on your PC, even from the tray. Choose a project there and confirm to save. Requires ClockR with the `/window/save-time/open` API. Stopping an automatic timer or work block uses ClockR's dedicated stop action, which can advance the work queue.
- **Delete** discards the current manual timer after a second tap within four seconds.

## Alexa prompt inbox

Choose **Prompt inbox** from the tray menu. Local apps can send text immediately. For voice input, [configure your Alexa skill and relay](alexa/README.md) and wait for **Alexa ready**. A new tunnel can take a few minutes to connect. Say “Alexa, ask neon fox to open my browser and open YouTube in it” in one sentence. For free-form text, use “Alexa, ask neon fox to send [your prompt].” The skill acknowledges delivery with “Sent to your computer.” Macro Deck only receives the text.

Add **Settings → Widgets → Add Prompt status** on any tab, place it and save. Tap the widget to open the inbox. This widget displays the newest prompt and the status reported for that prompt. A received prompt stays **Received** until a local client updates it.

The [Alexa setup and API guide](alexa/README.md) includes the [English interaction model](alexa/en-US.json), HTTPS relay, LAN access rules, and examples for other apps. The default local text URL is [http://127.0.0.1:8768/prompt](http://127.0.0.1:8768/prompt).

## Connect an Echo Show in Amazon Silk

1. Connect the display and PC to the same trusted home network. On the PC, open **Settings → General → Echo Show**. Choose the PC's home network address and press **Enable and get code**. If access is already on, press **Get new code**. These changes apply immediately.
2. In Silk, type the full address shown on the PC, including `http://` and the port. Use the private network address, for example `http://192.168.1.50:8768`. The private dashboard link containing `127.0.0.1` and `#` belongs only on the PC.
3. Enter the eight digits and tap **Connect**. The code works once for up to ten minutes. Five incorrect entries invalidate it. Bookmark the address and allow cookies. One browser stays signed in for up to 90 days across restarts. Clearing cookies, using private browsing or changing the PC address can require pairing again.
4. Manage access from the PC. Pairing another browser replaces the previous one. **Turn off and forget** disconnects the display and closes the network listener.

Macro Deck automatically plays a tiny muted looping video on the Silk dashboard. Tap the page once after opening or reloading it to also start silent audio. Both clips run locally. The dashboard checks playback when Spotify changes, when Silk returns to the foreground and every four seconds. If Silk requires another gesture, tap anywhere to resume.

If the page cannot load, check the address and port in Settings, keep Macro Deck running, and avoid guest Wi-Fi or network isolation. When the router changes the PC address, enable access again on the current address. If needed, run `scripts\display-firewall.ps1` and approve the Windows prompt. It allows only `outputs\MacroDeck.exe` on TCP 8768 from the local subnet on Private networks. Run it with `-Remove` to remove that rule. A different port requires a matching firewall rule.

**Use a trusted network only.** HTTP leaves the code, session and dashboard traffic unencrypted. Never forward this port to the internet. A signed-in display can trigger real deck actions, media controls and enabled Home actions. Anyone with physical access to it can tap the controls.

## Edit and test on this PC

Choose **Settings → Layout** and place the settings window beside the dashboard. Allow pop-ups for the local address if prompted. Changes appear in the paired tab as you work. Other clients see saved changes immediately.

- **Arrange** lets you select a shortcut in either window. Drag to swap places or use **Touch resize** and drag a highlighted corner. Width and height use a 1294 × 692 reference canvas.
- Turn **Snap to grid** off to move and resize tiles independently, including overlapping them. Grid guides and empty cells disappear. Use **Buttons** to fill an empty slot. Turning snapping back on aligns overlapping tiles to cells.
- With snapping on, choose **Edit grid**. Drag a blue divider on the dashboard to adjust neighboring columns or rows. You can also focus a divider and press arrow keys. Set 1–9 columns and 1–8 rows, then choose **Apply grid**. Keep enough cells for assigned buttons. Widget positions are preserved.
- **Test taps** simulates success or failure on the paired dashboard. Turn on **Simulate a failed action** to check error feedback. Normal operation resumes when you leave this mode.
- **Buttons** lets you select a slot, change a label, icon or action, swap assignments with **Move button**, or remove a button. Tap a **+** on the normal dashboard for a website, Store app (ChatGPT or Spotify), Windows app (.exe), file, text or Home Assistant action. Use the Windows picker for a new file or executable. A Home button can target a shortcut, light, curtain or existing scene.
- **Appearance** controls shortcut colors, spacing, corners, icon and label size, labels and empty slots. Choose **Layout** to set an individual shortcut’s shape and background.
- **Widgets** manages the clock, Spotify, news, stocks, system monitor, microphone, volume, calendar, Google Tasks, battery and Codex usage. Each widget can be positioned independently even when the shortcut grid is locked. The clock allows taps to pass through to the shortcuts underneath.
- **Background → Heatwave → Animation speed** controls the waves and tap ripples on both screens. Use 1× for normal motion, 0× to pause and negative values to reverse the waves. Turn on **Separate Echo speed** to set a different rate for paired displays. The preview uses the Echo settings. **Echo noise** defaults to 8% and **PC noise** to 25%. Set either to 0% for smooth waves. Save to apply changes to paired displays.
- Switch off **Ripple on press** in Heatwave or **Splash on press** in Liquid Ether to keep the background moving without a burst on each tap. The press-only option is suspended while tap effects are off. For ASCII gradient, set **On press** to **None**.
- **Home Assistant** can hide **More scenes** and **Unavailable** separately. Light buttons show the requested state immediately and fall back to the device state on failure or timeout.
- **General** includes live execution, display pairing, port, parallel actions and timeout. A port change takes effect on restart. The Home Assistant section has the enable switch and local credential controls.

Undo and redo work until you save. **Save changes** writes the profile and updates open dashboards. **Done** closes the window. **Discard & close** drops only the unsaved draft. Credential changes apply immediately. **Reset layout** restores even shortcut cell sizes at the current grid dimensions. **Reset appearance** preserves tile geometry.

The first save creates `%LOCALAPPDATA%\MacroDeck\deck.local.json`. Subsequent saves keep the previous version beside it with a **.bak** suffix. To restore, stop Macro Deck, copy the current file somewhere safe, then replace it with its backup. When started with an explicit config path the editor writes that file. The [sample deck](config/deck.json) contains only public example websites. The development launcher edits a separate dry-run profile in work.


## Tabs and widgets

Open **Settings → Tabs** to create, duplicate, rename, reorder or remove tabs. The first tab stays pinned. **Empty tab** starts with no shortcuts, clock or Spotify. Toggle **Layout → Shortcut grid** to hide or restore a tab’s shortcuts without losing assignments. A tab with no assigned buttons hides empty slots during normal use. Each dashboard keeps its own grid, clock, Spotify widget, and button styling. The wallpaper, Home controls and macro library are shared. Use the tab selector when editing the layout or buttons. Removing a shared shortcut from one tab leaves its other assignments intact.

Open **Settings → Widgets** and select a widget. Drag it or its corners on the main screen, expand **Position on dashboard**, or enter dimensions and coordinates. X and Y locate the widget’s bottom-left corner on the full 1294 × 692 dashboard. Both are zero at the bottom left, and Y increases upward. Arrow keys move one step, Shift with an arrow moves ten. **Floating** removes the panel. With Floating off, set the background color, opacity and corner radius. Save to apply changes to all displays.

**Customize elements** is available for individual shortcuts in Layout, widgets in Widgets, dashboard controls in Appearance and device cards in Home Assistant. Select an element to change its visibility, scale, color, weight, opacity, fill, rounding, inset or offsets. **Reset element** restores inherited styling. While editing on the dashboard, focus the move handle and press Delete to clear a slot or remove a widget. Clock and Spotify have the same Remove action as other widgets. Add them back from Widgets. Changes stay in the draft until you save.

**Add time** in Tabs switches to that tab daily in the display's local time. Each time must be unique. At startup the last scheduled tab is selected, including across midnight. A manual selection holds until the next switch. Duplicate a tab to prepare a second layout without copying its schedule.

Under **Background → Transitions & schedule**, add a copy of each design, then choose interval or time of day. **Load** brings a copy back into the editor and **Update** replaces a saved design. Fade controls crossfades. Photo zoom controls the amount of enlargement and its duration. Scheduled playback resumes when you leave the Background editor.

**Clock** offers Classic, Minimal, Duotone and Stacked faces. Toggle the dial, digital time and date independently. Use **Fit clock width** in the dashboard editor to trim the sides of a card. Floating clocks and watchlists use the visible content for dragging, so even a large frame can reach the top and right edges. Under **Spotify**, choose **When Spotify closes** to leave the space empty or assign a replacement widget. Pick an existing widget or create a new replacement from the dropdown. Each keeps its own position and size. Select either widget in the editor to preview it. The Codex widget also supports a replacement with **Only when Codex or ChatGPT is open** enabled.

Widgets wait 300 milliseconds before starting automatic refreshes, so you can pass through a tab without fetching data. Switching tabs or hiding the dashboard stops that display's widget polling and cancels outstanding quote requests. Other displays can keep refreshing their visible widgets. A visible Spotify widget keeps the Windows media monitor active even when it is waiting for Spotify to open. After the last display leaves that tab the monitor stops. Codex usage refreshes every two minutes while visible. Home Assistant keeps its shared event connection.

Widgets share matching requests while they are in progress. Visible Google Tasks widgets refresh each minute. The PC shares list results for 45 seconds and list names for up to ten minutes. Completing a task clears that list's cache. Disconnecting or switching accounts clears all cached lists. Hidden slideshows stop reading images, and the inbox reconnects on return. Calendar and news code loads when those widgets appear.

### Optional widgets

- **System** can show numbers, rolling charts or both. Toggle CPU, RAM, GPU, VRAM and network traffic independently. Set the sample interval, history and columns. GPU counters use the busiest engine on the adapter with the most dedicated memory. The first rate sample needs two readings.
- **Microphone** toggles the default Windows input mute. **Volume** controls the default output with a slider and adjustable steps. Hide the slider or either button to change the controls. Both require live actions.
- **Battery** uses Windows-reported PC and Bluetooth or HID battery levels. Disconnected devices are hidden unless you enable last readings. Some wireless receivers and vendor-specific devices do not expose their level.
- **Codex** uses the signed-in desktop CLI's account limits and reset times. The token total comes from the latest available local Codex thread. It excludes ChatGPT conversations. These values can be shown on a paired display.
- **Calendar** combines multiple [Google Calendar iCal feeds](https://support.google.com/calendar/answer/37648?hl=en) shared across calendar widgets. Go to Google Calendar settings, select the calendar, then copy **Integrate calendar → Secret address in iCal format** into the widget's connection field. Choose a name and a color, press **Add calendar**, then repeat for each feed. In day columns, each event uses the color included in the event when available, otherwise the selected calendar color. Connections and color updates take effect immediately. The PC stores the URLs separately in a Windows DPAPI file beside the deck profile. Never share that URL. Event names, times and locations are available to paired displays while a calendar widget is enabled. Choose the next hour, two hours, today, this week (Monday start), or seven days starting today. Choose an agenda, day columns or a strip independently of size.

- **Google Tasks** shows unfinished tasks from the lists checked in each widget. Tap anywhere on a task in Live mode to complete it in Google Tasks. A failed tap leaves the task available to retry. Dry run leaves Google unchanged. Paired displays can read and complete tasks in saved visible lists. Manage lists and create tasks in Google Tasks.

### Connect a Google account

Calendar and Tasks share one optional connection on the PC. In a Google Cloud project, enable the [Calendar API](https://console.cloud.google.com/apis/library/calendar-json.googleapis.com) and/or [Tasks API](https://console.cloud.google.com/apis/library/tasks.googleapis.com). Configure the consent screen and add yourself as a test user if applicable. Create a [Desktop app OAuth client](https://console.cloud.google.com/auth/clients) and download the JSON file. Keep that file private.

Open **Widgets → Calendar** or **Add Google Tasks**, choose the client JSON under **Google account**, select the services and click **Sign in with Google**. Grant the selected permissions in the browser on this PC. Calendar uses read-only access. Google requires Tasks write access to mark tasks complete. The PC stores the connection in a separate Windows DPAPI file. **Disconnect Google** removes the local connection for both services. To revoke access at Google, use [Google account connections](https://myaccount.google.com/connections).

With Calendar connected, the dashboard uses the calendars selected in Google Calendar. Individual [event colors](https://developers.google.com/workspace/calendar/api/v3/reference/colors) override the [calendar background color](https://developers.google.com/workspace/calendar/api/v3/reference/calendarList). Day columns use colored blocks. Agenda and strip views use a color bar. Disconnecting restores the saved iCal feeds.

### Material Design icons

Use **Buttons → Material icons** for a shortcut, or choose an icon in a widget's **Customize elements**. The optional library loads from `icons/mdi.json` beside the executable or via **Choose pack**. Selections store just the chosen vector path in the profile. Set icon color independently of the tile and element fills. Clear the fill for transparency.

To rebuild the 7,447-icon library from the upstream [Material Design Icons](https://pictogrammers.com/library/mdi/) used by the [SimplyJames pack](https://macro-deck.app/store/com.simplyjames.mdi-icons), run these commands from the repository root in PowerShell.

```powershell
New-Item -ItemType Directory -Force work/mdi-pack
npm.cmd pack @mdi/svg@7.4.47 --pack-destination work/mdi-pack
tar.exe -xf work/mdi-pack/mdi-svg-7.4.47.tgz -C work/mdi-pack
node scripts/mdi-pack.mjs
```

The converter copies the license with the vector library. Keep both files together.

### News and stocks

Use **Add output box** to place a scrollable Markdown viewer. Choose **Add news button** for each saved research request. Set the button title, prompt, model and **Show answer in** destination. Multiple buttons can use the same output on that tab. Choose **This card** to keep an answer inside its own button. The model picker reads the local Codex model catalog at most once per day. Existing cards default to GPT-6 Luna.

News settings estimate the word count for the selected destination using browser text wrapping. The estimate reserves space for the headline, footer and paragraph breaks. Each request gets a separate shared instruction with that display's estimated word budget. **Show sources** controls citations and the footer link. **Use various sources** requests 2–10 independent publishers where available, including when links are hidden. The site count is a target. Longer responses still scroll.

With live actions enabled, tapping a button uses the signed-in desktop Codex CLI to run a web search. Searches use account quota and require internet access. Check the linked sources before relying on a generated answer. The PC runs one search at a time with a 60-second timeout. Paired displays can trigger saved prompts. Dry run sends no search.

**Add stocks** creates a separate watchlist. **Compact** displays inline quotes and **Grid** stacks the fields. Choose a default value, then override any ticker with Price, Change % or Price + %. **Stock spacing** sets the gap between quotes. **Label & value spacing** sets gaps inside each quote. Both accept zero. **Text size** stays fixed in dashboard units when resizing. **Fit rows** adjusts the height and overflow scrolls.

Type a company name or ticker in **Search Yahoo Finance**. The PC sends the search text to Yahoo Finance after a short pause. Select a result by exchange or choose **Enter symbol manually** for an exact symbol such as **BRK-B**. Edit any display name, reorder tickers, or choose **Only** to keep one symbol. Save to load quotes. The initial list includes the S&P 500, Dow Jones Industrial Average, Nasdaq Composite and Bitcoin in USD. Changes use the previous available daily close.

While a stocks widget is visible, the PC requests saved symbols in small batches from Yahoo Finance's public chart endpoint, which has no API key or availability guarantee. Quotes may be delayed. All screens share the PC cache. The default interval is 30 minutes and accepts 5–1440 minutes. Failed refreshes keep the last values marked with an amber dot and retry after five minutes while visible.

## Shortcut animations and media colors

Set the default shortcut animation under **Appearance**. Pick a different animation or disable it for a specific shortcut under **Buttons**. **Apply to all** clears individual overrides. These animations work independently of wallpaper effects and respect the browser's reduced motion preference. Select **Control style** on Spotify, Volume or Microphone to preview Classic, Circle, Square, Glass, Halo or Satin. **Customize elements** also supports an independent pause icon. The **Media controls** section in Widgets → Spotify sets the previous, next, play/pause and play button fill colors for the current tab.

## Custom icons

In **Settings → Buttons**, select a tile and choose **Import image**. The browser decodes PNG, JPEG, WebP, BMP, GIF and supported AVIF files locally. The app saves only a compressed WebP copy with a maximum long edge of 384 pixels. The original stays on disk. A picture uses the first frame of an animated file.

Drag the picture in the square or use **Horizontal** and **Vertical**. **Zoom** crops inside the frame. **Icon size** changes the size on the tile. Choose **Reset frame** to center the image again or remove it to return to a built-in symbol. Save when the preview looks right. If your local profile includes an `images` dictionary of named WebP data URLs, the editor also shows an app icon library.

Choose **Shape → Fit to logo** to hide the label and tile. New logos use a transparent edge by default. Choose **Logo edge → Theme** or **Custom color** to add an outline. Use a PNG or WebP with a transparent background. An opaque screenshot will still look rectangular. **Copy AI prompt** copies a generic image preparation request to the clipboard. The app does not upload the image.

## Home Assistant

The PC connects only while Macro Deck is running. It loads the connection from `%LOCALAPPDATA%\MacroDeck\home.local.json`. The default origin is `http://homeassistant.local:8123`. Set `MACRODECK_HA_URL` to override it, or create a local JSON file before pairing. The sample below uses placeholder names. Replace them with your existing entities and server address.

```json
{
  "server": "https://homeassistant.example.org",
  "extra": ["switch.example", "automation.example"],
  "fallback": {
    "cover.example": {
      "open": "scene.example_open",
      "stop": "scene.example_stop",
      "close": "scene.example_close"
    }
  }
}
```

The optional `extra` list allows specific switches and automations. Lights, covers, scenes and scripts are discovered automatically. The optional `fallback` map routes a cover's open, stop or close request to an existing scene only when its entity reports unavailable. An offline device might still be unable to respond. Position controls return when the device reconnects. A successful response means Home Assistant accepted the request.

Open **Settings → Home Assistant** to enable the Home tab or manage credentials. The app creates no devices or automations. Add a Home Assistant button to a main slot to run a shortcut, operate a device or activate a scene. Multi-step actions run in order with a minimum timeout of 25 seconds. If one fails, earlier actions may have already run.

Connection status appears under **Settings → General**. The backend subscribes to state changes through WebSocket and uses REST for service calls. The Windows account stores the protected session in `%LOCALAPPDATA%\MacroDeck\home.dpapi`. To pair, use **Connect with token** or **Replace token** and supply an existing Home Assistant access token. **Forget on PC** removes the local credential. Revoke a session through Home Assistant separately if needed. The optional `MACRODECK_HA_TOKEN` environment variable overrides the saved credential at startup. Windows DPAPI protects the stored session for the current Windows user. Prefer HTTPS. HTTP is unencrypted and should be used only on a trusted network. Neither credentials nor the full state registry are published to the dashboard.

## Live actions and dry run

To simulate all commands, switch off **Settings → General → Enable live actions** and save. To enable them again, review the targets, turn the switch on, save and confirm. Saved actions are available with General, Appearance and Home Assistant settings open. Buttons and Arrange reserve dashboard taps for editing. Test taps affects only the paired tab. Changing modes leaves any previously dispatched actions running.

Web addresses open through their Windows association. An executable starts directly with its parent folder as working directory and no supplied arguments. A file uses the associated open verb, which can run code for some file types. Only configure trusted local paths. Success means Windows accepted the launch. The app does not force focus, wait for a website to load or kill a launched program when an action times out.

For a text button, **hover your PC mouse over an editable field until it shows the I-beam**, then tap the shortcut on the paired display. Keep the pointer still and release modifier keys. Macro Deck clicks there, replaces the Windows clipboard with the saved text and presses Ctrl+V. It sends no Enter or Tab keystrokes. The target app decides how it handles pasted text. Custom cursors, elevated apps and locked desktops may block this. Avoid storing secrets in JSON. Do not retry a timed-out launch until you have checked whether it ran.

Spotify metadata and artwork come from Windows Global System Media Transport Controls. The player appears while a desktop Spotify window is open, including when minimized. Closing to the tray hides it. If Windows has not published a session yet, start playback in Spotify. Previous, toggle and next target Spotify alone. Dry run still displays real metadata.

## Physical preview

Open **Settings → Appearance → Display calibration**. Hold a physical ruler to the screen and adjust the line to **50 mm**. Choose **Apply size**. Macro Deck calculates the width of an 8.7-inch diagonal at 67:40 from your measured pixels per millimetre. The calibration is stored for that browser origin. Repeat it after changing monitor, zoom or scaling. If the preview cannot fit, a warning appears and the deck shrinks to fit. Enlarge the window or use browser fullscreen for a true-size preview. Choose **16:9 preview** to fit a widescreen dashboard inside the browser window without a ruler. Use **Fit window** to return. The target is landscape. The frontend measures the available viewport and aligns its local clock to minute boundaries.

## JSON reference

The schema remains version 1. `profile` names the active deck. `slots` contains 16 assignments in the original row-major order. Each empty string reserves a place. Move an ID to change its assignment. The editor stores the position and shape of each slot separately in `display.tiles`. A macro can appear at most once. Remove a macro from `macros` if it should no longer be addressable by ID. An unassigned registry entry can still be requested by authenticated clients.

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
- `store-app` accepts the ChatGPT and Spotify Windows application IDs and launches through AppsFolder.
- `website` accepts absolute HTTP or HTTPS addresses. `file` and `executable` accept absolute local drive paths. Direct executable targets must end in `.exe`. `text` pastes at the PC pointer as described above. Values are capped at 8,192 UTF-16 units.
- Icons include `mail`, `file-text`, `sheet`, `presentation`, `graduation-cap`, `brain`, `code-xml`, `orbit`, `play`, `chess-knight`, `keyboard`, `chart`, `folder`, `globe`, `app` and `text`. Colors use six hexadecimal digits following `#`. To add an icon, extend the Go allowlist and named imports in `web/src/model.ts`, then rebuild.
- `port` allows 1024 through 65535. Automatic fallback applies only to 8768. `workers` allows 1 through 8 concurrent actions. `timeoutMs` allows 100 through 30000 ms. Defaults are three actions and five seconds.
- Save UTF-8 JSON. Invalid startup settings stop the launch. The default profile also accepts the original format with no `home` or `display` fields. The editor adds those defaults on save. `home` actions use a shortcut such as `preset/1` or a device command such as `light.example/toggle`.

## KeyWeft import

The optional importer reads a local KeyWeft backup. Automatic selection takes the first 16 distinct valid website and executable actions from the active profile in ascending scan code order. To specify a different order, append up to 16 standard scan codes. Review imported paths before enabling live actions. Backup files and custom profiles belong outside source control.

```powershell
go run ./cmd/importdeck "C:\path\to\backup.json" "config\candidate.local.json"
.\scripts\launch.ps1 -Config "config\candidate.local.json"
```

The importer creates a new file in dry run and refuses to overwrite an existing file. Assign descriptive labels and icons in Settings. Review the result before replacing your deck. Keep the original backup outside this project.

## Architecture and trust boundary

| Package | Responsibility |
| --- | --- |
| `cmd/macrodeck`, `assets.go` | Load the dashboard and defaults, verify external renderers, manage the tray and handle shutdown. |
| `internal/config`, `internal/keyweft` | Validate settings and typed actions, project safe button metadata, import selected backup bindings. |
| `internal/server` | Standard Go HTTP routing, loopback binding, origin checks, authentication, deadlines and asset caching. |
| `internal/state` | Serialize state changes and SSE subscriptions under one lock. Share one encoded delta between subscribers. |
| `internal/macros` | Resolve stable IDs, bound concurrency, prevent same-ID overlap, assign run numbers and handle cancellation. |
| `internal/windows` | Check interactive desktop, call ShellExecuteExW, CreateProcessW and SendInput, release handles. |
| `internal/home` | Project supported entities, subscribe to state changes, protect the session in Windows and validate service calls. |
| `internal/media` | Manage a WinRT MTA thread, asynchronous COM delegates, Spotify matching and event subscriptions. |
| `web/src` | Svelte 5, TypeScript, named Lucide icons, native CSS variables, viewport calibration and reconnect logic. |

The PC editor binds to IPv4 loopback. A per-process random bearer key reaches the frontend in the URL fragment. The tab removes the fragment and keeps the key in session storage. Authenticated fetch reads a one-line JSON SSE stream. The public HTML carries no action targets. Browser requests with a foreign host, origin or fetch site are rejected. There is no CORS grant. The editor requires a matching origin for mutations. Calendar requests support bounded date ranges. Other dashboard API requests reject query strings. The private settings response contains the local macro targets. Protect the session link like a password.

| Request | Behavior |
| --- | --- |
| `GET /api/events` | Fresh snapshot followed by sequenced Home and result changes. A save publishes a new snapshot. |
| `GET /api/media` | Spotify updates while the current dashboard needs them. |
| `GET` and `PUT /api/settings` | Read or replace the profile. A revision check prevents stale edits within the running instance. Enabling live actions requires explicit confirmation. |
| `POST /api/pick/{kind}` | Open the native Windows file or executable chooser. A new local target must come from the chooser. |
| `PUT /api/home/action` | Validate a command and route it through the same bounded execution engine. |
| `PUT` and `DELETE /api/home/token` | Verify and protect an existing access token or remove the local credential. |
| `GET /api/health` | Authenticated readiness check for tests. The UI never polls it. |
| `GET`, `PUT` and `DELETE /api/remote` | PC only. Check status, enable access and issue a new code, or disable access and forget the display. |
| `POST /api/login` and `POST /api/logout` | Display only. Exchange a one-use code for a persistent cookie or invalidate it. |
| `POST /api/run/{id}` | 202 and a run number, 404 for an unknown ID or 429 when busy. Media IDs are `media:previous`, `media:toggle`, `media:next`. |
| `DELETE /api/run/{id}/{run}` | Cancel a specific in-flight run. Returns 204 or 404. |

There are at most 16 event subscriptions and 32 queued events per subscription. A stalled reader is dropped and reconnects with a fresh snapshot. The client also resynchronizes after a sequence gap. The engine retains the worker slot for an uninterruptible native call until it returns, even if its deadline has already been reported. Only the developer and benchmark binaries built with `-tags decktools` expose `-dev`, `-stdio` and traffic counters.

The optional display listener binds one private IPv4 address and accepts peers on that subnet. It serves the dashboard, events, backgrounds, assigned buttons, media and Home actions. Settings, token management and pickers stay on loopback. Silk receives an HttpOnly, SameSite=Strict cookie scoped to `/api/`. Cookies can be shared across ports on the same host. The sidecar `<profile>.remote.local.json` holds the address, session digest and expiry. Pairing codes stay in memory. The app assumes a trusted Windows account, PC and network. The optional firewall helper runs separately. To exercise the display flow with a temporary dry-run profile, run `node tests/display.mjs <PC-IPv4>` on a trusted network.

## Build, test and measure

The release is Windows amd64. This build used Go 1.27.5, Node 22.15.0, npm 10.9.2, Svelte 5.63.0, TypeScript 5.9.3 and Vite 8.4.6. A portable Go toolchain in `work/go/bin` is used when present. Otherwise scripts find `go.exe` on PATH. The toolchain and browser automation packages are development tools. The release runs independently.

```powershell
.\scripts\build.ps1
.\scripts\dev.ps1
.\scripts\test.ps1 -Backup "C:\path\to\backup.json"
.\scripts\profile.ps1
.\scripts\benchmark.ps1
```

- Build uses `npm ci`, checks Svelte and TypeScript, builds assets and compiles Go with CGO disabled. Stop the release before replacing it. The source embeds the top-level JS and CSS under `web/dist/assets`, the entry page and a manifest, so build the frontend before manual `go test ./...` on a fresh checkout. The development launcher watches frontend files and forces dry run. Refresh after a frontend rebuild. Stop with Ctrl+C.
- After preparing the Material Design icon library as described above, run `.\scripts\release.ps1 -Race` to build in a fresh staging directory, run the tests and create a Windows ZIP and SHA-256 checksum in `outputs`. The archive contains only the executable, matching backgrounds, icon library and notices.
- Tests use Playwright Chromium. On a fresh machine, run `web\node_modules\.bin\playwright.cmd install chromium` after building. The optional backup argument adds a read-only comparison. Set `$env:MACRODECK_VERIFY_HOME="1"` for read-only checks of the paired Home Assistant targets on this PC. Live Home requests are tested on a local mock only. Tests create a project-local marker program in `tests/sandbox`. No selected action is invoked live. For race detection use `-Race` with a compatible Windows C compiler. The test script enables CGO temporarily and detects the project-local LLVM-MinGW toolchain in `work` when present. It restores the environment after testing.
- The [measurement procedure](benchmarks/README.md) describes the raw CSV files and report. Install its Python dependencies for benchmarks only. `-Smoke` runs short checks in `work`. A full run writes new measurements to `benchmarks/raw-v2` and generates `reports/Macro-Deck-v2.pdf`. Archive previous measurements before a new full run.
- Third-party notices are in [THIRD-PARTY-NOTICES.txt](THIRD-PARTY-NOTICES.txt). Keep them with redistributed copies and review personal configuration before sharing a build.

## Implementation references

Home Assistant documents its [authentication flow](https://developers.home-assistant.io/docs/auth_api/), [state subscriptions](https://developers.home-assistant.io/docs/api/websocket/), [REST API](https://developers.home-assistant.io/docs/api/rest/) and [cover controls](https://www.home-assistant.io/integrations/cover/).

The HTTP and embedding boundaries use Go's [net/http](https://pkg.go.dev/net/http) and [embed](https://pkg.go.dev/embed). Microsoft documents the [Windows media session manager](https://learn.microsoft.com/en-us/uwp/api/windows.media.control.globalsystemmediatransportcontrolssessionmanager), [ShellExecuteExW](https://learn.microsoft.com/en-us/windows/win32/api/shellapi/nf-shellapi-shellexecuteexw), [CreateProcessW](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-createprocessw) and [SendInput](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-sendinput). The WinRT method order and delegate identifiers were checked against Windows SDK 10.0.26100.0 headers. Frontend references include [Svelte lifecycle hooks](https://svelte.dev/docs/svelte/lifecycle-hooks) and [Vite production builds](https://vite.dev/guide/build).

