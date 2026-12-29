# Macro Inbox

Macro Deck accepts plain text from the configured English (US and UK) Alexa skill. The inbox never executes a macro or connects to an AI. It holds the ten newest prompts in memory, newest first. Exiting Macro Deck clears them. Closing a browser window leaves the tray app running.

## Try it

1. Choose **Prompt inbox** from the tray. Local prompts work immediately. Voice input requires your own Alexa skill and relay as described below.
2. Wait for **Alexa ready**. The first connection after sign-in can take a little time.
3. Say the entire request in one sentence, for example “Alexa, ask macro inbox to open my browser and open YouTube in it.” Expect “Sent to your computer.” The inbox receives “open my browser and open YouTube in it.”
4. For any other opening, use “Alexa, ask macro inbox to send [your prompt]” in one sentence. For example, “Alexa, ask macro inbox to send blue skies over the mountains” delivers “blue skies over the mountains.” If you prefer a follow-up question, say “Alexa, open macro inbox” by itself.
5. For the compact widget, choose **Settings → Widgets → Add Prompt status** and save. Tap the widget to open history. It reflects the latest prompt.

Alexa transcribes speech. The PC gets a slot value, so punctuation, capitalization, and numbers can change. [AMAZON.SearchQuery](https://developer.amazon.com/en-US/docs/alexa/custom-skills/slot-type-reference.html#amazonsearchquery) needs a carrier phrase for one-turn intent samples. “Send” introduces free text. For common openings like “write a list” or “open my notes”, the corresponding Forward intent restores the first word. If Alexa asks again, give the whole instruction after its question.

## Read the prompts

The default base address on this PC is `http://127.0.0.1:8768`. The prompt routes also accept `localhost`. Use the port from the dashboard address if the default is busy.

| Method and path | What it returns |
| --- | --- |
| `GET /prompt` | Latest UTF-8 text, with an `X-Prompt-ID` response header. Empty inbox returns HTTP 204. |
| `GET /prompt/history` | A JSON array of up to ten entries, newest first. Reading never consumes a prompt. |
| `GET /prompt/events` | A server-sent event on connection and on changes. Idle streams send a comment every 20 seconds. Each event contains `{history, alexa}`. |
| `GET /prompt/inbox` | Inbox window with the latest prompt and recent history. |
| `POST /prompt` | PC only. Send `text/plain` with at most 8,192 bytes of UTF-8. Returns the new local entry. |
| `PATCH /prompt/{id}` | PC only. Send `application/json` with `{"status":"working"}`, `{"status":"finished"}` or `{"status":"failed"}`. Returns the updated entry, or 404 after eviction. |

Each entry has `id`, `text`, `receivedAt` (UTC), `source` (`alexa` or `local`), and `status` (initially `received`). “Received” only confirms delivery. A future consumer can report progress. The inbox cannot show an instruction that never reached the PC. The Alexa connection indicator is separate from task status.

Example PowerShell client

```powershell
$base = 'http://127.0.0.1:8768/prompt'
(Invoke-WebRequest -UseBasicParsing $base).Content
Invoke-RestMethod "$base/history"
$entry = Invoke-RestMethod $base -Method Post -ContentType 'text/plain' -Body 'Hello from a local app'
Invoke-RestMethod "$base/$($entry.id)" -Method Patch -ContentType 'application/json' -Body '{"status":"finished"}'
```

For continuous input use `curl.exe -N http://127.0.0.1:8768/prompt/events`. Treat each event as a complete snapshot. Process unseen IDs oldest first and track status changes by ID. Repeated text can have different IDs. This is a bounded cache, so a client that falls more than ten messages behind can miss entries.

With **Display access** enabled and `shareOnLAN` true, other devices on that private subnet can read the inbox, history, latest text and stream without pairing, over HTTP. Replace the loopback address with the IPv4 address shown in Display settings. Only use this on a trusted network. For paired access only, set `shareOnLAN` to false and restart. Turning off display access closes the LAN listener. The editor and other deck APIs retain their existing restrictions. Browser clients must be same-origin. Native apps and scripts can read directly.

## Alexa Developer Console

The skill can keep the display name **My computer**. Its spoken invocation is **macro inbox**.

- Create a custom skill in the [developer console](https://developer.amazon.com/alexa/console/ask). Copy its skill ID to the local settings below. Enable US English and add UK English if needed. Keep [en-US.json](en-US.json) as the shared source. In the US locale, use **Build → Interaction Model → JSON Editor**, save and build. [Amazon syncs the model to UK English](https://developer.amazon.com/en-US/docs/alexa/custom-skills/add-additional-locales-of-the-same-language-to-your-custom-skills.html) on each primary build.
- In **Build → Endpoint**, select **HTTPS** and set the default region to `https://your-site.netlify.app/alexa`. Choose the certificate option for a subdomain covered by a trusted wildcard certificate. No additional regions or account linking are needed.
- Under **Test**, select **Development** and **English (GB)** for a UK Echo or **English (US)** for the US model. Try `open macro inbox` in the simulator without the wake word. The Echo must be linked to the same Amazon account. See [Amazon's testing guide](https://developer.amazon.com/en-US/docs/alexa/devconsole/test-your-skill.html).
- If PC Commander requests account linking, Alexa has selected a different skill. Use the exact name **macro inbox**. This skill does not ask for a website login or a connection code.

## If the simulator works and the Echo cannot find the skill

1. In the Alexa app, check that the Echo is registered to the developer account. Check **Devices → your Echo → Settings → Language** separately from **More → Settings → Alexa on This Phone**. Each can use either English (United Kingdom) or English (United States). The two settings can differ.
2. Go to **More → Skills & Games → Your Skills**. Swipe the filter row sideways to find **Dev**. In Alexa+, go through **More → Alexa+ Store → Browse Alexa Skills and Games** first. Look for **My computer** under **Dev**, then tap **Enable to Use** if offered. The development version is private and can be absent from public search.
3. Say “Alexa, open macro inbox” by itself. After Alexa asks for text, say “hello from my echo.” Only the reply should appear in the inbox. If the Echo cannot find it, check the last request in Alexa voice history for the words it heard. A different Amazon account needs separate access, for example through a private beta.

See Amazon's [device and phone testing instructions](https://developer.amazon.com/en-US/docs/alexa/test/test-your-skill-overview.html) and [invocation name guidance](https://developer.amazon.com/en-US/docs/alexa/custom-skills/choose-the-invocation-name-for-a-custom-skill.html).

## Transport and recovery

The stable HTTPS address runs [the relay function](relay/functions/voice.mjs). Netlify Blobs holds the current tunnel URL, its expiry and the skill ID when compact delivery is enabled. Amazon, Netlify and the active tunnel provider process requests in transit. The relay never stores prompt history.

On the primary [Cloudflare Quick Tunnel](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/), the PC verifies Amazon's original signed request. If the hostname stays unreachable for ten minutes, Macro Deck requests another one while the optional [localhost.run backup](https://localhost.run/docs/free-tier) stays available. It switches back only after a successful relay registration. Both services use temporary addresses and can be unavailable. The Alexa endpoint stays the same.

On the backup, [the relay](relay/backup.mjs) verifies Amazon's original request with the ASK SDK and checks the skill ID and timestamp. It can answer “open macro inbox” without waiting for the slower connection. When you send text, it forwards the request ID, timestamp, skill ID, intent and text with an HMAC-SHA256 tag. Macro Deck verifies the tag, skill and timestamp before accepting the message. Keep both the registration key and its SHA-256 digest secret. Older receivers continue to get the full signed envelope.

Both routes enforce a 150-second timestamp tolerance, share duplicate detection and confirm delivery only after the PC accepts the text. If Alexa cannot confirm delivery, check history before repeating the instruction. A response timeout can happen after a message arrives. Neither tunnel exposes the editor or prompt history. See [Amazon's HTTPS requirements](https://developer.amazon.com/en-US/docs/alexa/custom-skills/host-a-custom-skill-as-a-web-service.html).

The default Windows tray instance reads `%LOCALAPPDATA%\MacroDeck\alexa.local.json`. Its private `key` is used to register the tunnel. Keep it out of source control. Set `skillId` to the full `amzn1.ask.skill.…` ID and `relay` to your own Netlify HTTPS endpoint. The optional `backup` and `shareOnLAN` flags default to false. Set `backup` to false to use Cloudflare only. Move this file out of the profile folder and restart to disable remote Alexa reception. For voice input, put the Windows x64 `cloudflared.exe` from [Cloudflare releases](https://github.com/cloudflare/cloudflared/releases) beside `MacroDeck.exe`. The standard ZIP omits this optional tool. Custom profiles, previews and automated test servers do not start a relay.

For automatic startup, place a shortcut to the EXE in `shell:startup`. If the PC sleeps or the app is closed, Alexa cannot deliver a prompt. Wait for **Alexa ready** after waking the PC.

Deploy the contents of `alexa/relay` to your own Netlify project using the included `netlify.toml`. The Netlify environment variable `REGISTRATION_SHA256` is the lowercase hexadecimal SHA-256 digest of the random registration key. After rotating the key, update the digest, redeploy and restart the tray app.

Run `go test ./internal/alexa ./internal/server` and `node tests/prompts.mjs` after rebuilding. For relay tests, run `npm ci` and `node --test backup.test.mjs` in `alexa/relay`. The optional external backup test requires `MACRODECK_TEST_TUNNEL=1` and serves only an empty readiness response.
