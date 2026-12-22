# Phase 0 findings: proving the foundation on Debian 13

Date: 2026-12-22
Status: passed with one P0 caveat (login is not persisted across restarts)

## Environment

- Debian 13.7 (trixie), GNOME Shell 48.7 on Wayland
- Go 1.27.5, Node 26.14.0, Wails v3.1.0, npm 11.21.3
- GTK4 4.18.6, WebKitGTK 6.0 2.54.5, GStreamer good/bad/libav installed
- `playerctl` 2.4.1 installed for the MPRIS probe
- Repo lives on an exFAT volume (`/media/yudz/FLASHDISK`), see "exFAT" below

## Result summary

| Experiment | Result |
| --- | --- |
| E1 hidden playback | PASS. YouTube Music plays inside a hidden Wails window, audio keeps playing while hidden. |
| E1 login persistence | PASS after patching Wails. Session survives restarts once WebKitGTK persistent cookie storage is enabled. |
| E2 data channel | PASS with option A: injected script + WebKitGTK script message handler + `RawMessageHandler`. |
| E3 controls | PASS. Play/pause, next and previous work by clicking real player bar elements. |
| E4 show/hide | PASS. Window can be shown, focused and hidden from Go. |
| E5 origin isolation | PASS with caveats. The page cannot reach bound Go methods; `window._wails` is present but limited. |

## E1: hidden playback

The hidden window loads `https://music.youtube.com` and plays audio through the
system output. `video.currentTime` advances while the window is hidden, and the
data channel keeps reporting.

Login initially did not survive a restart. WebKitGTK keeps cookies in memory
unless the application calls `webkit_cookie_manager_set_persistent_storage`.
Wails v3.1.0 never configures the cookie manager on Linux, so no cookie
database was written. Evidence: `~/.local/share/greatlyric` only contained
`storage`, `serviceworkers` and `mediakeys`; there was no cookie file anywhere,
while HSTS and IndexedDB were persisted.

Fix applied: a local Wails fork under `.internal/wails-fork` (gitignored) with
a small patch in `pkg/application/linux_cgo.go`. Right after
`webkit_network_session_get_default()`, the patch enables SQLite cookie
storage at `$XDG_DATA_HOME/<program name>/cookies.sqlite`, which is the same
directory WebKit already uses for its other data. `go.mod` points at the fork
with a `replace` directive.

Verified: after logging in, `cookies.sqlite` contained 51 cookies (youtube.com,
google.com, google.co.id, accounts.google.com). After a full app restart the
cookie database was intact and YouTube Music resumed the last track with the
account still signed in.

Published: the fork lives at https://github.com/Great-YUDZZ/wails with the
module under `v3/` and tag `v3.1.0-greatlyric.1`. `go.mod` points at it with a
`replace` directive. Next step is sending the patch upstream (issue #5799).

Options considered:

1. Vendor or fork Wails with the patch (chosen, local fork for now).
2. Wait for an upstream Wails option. Issue #5799 requests cookie access but
   sits in the "Future" milestone, so it would block a P0 requirement.
3. Accept re-login per launch (not acceptable for P0 F1 "login tersimpan").

## E2: data channel (option A chosen)

Mechanism:

- Wails injects `window.webkit.messageHandlers.external` into the webview.
- Go injects a probe script into the YouTube Music page.
- The script polls `navigator.mediaSession.metadata` and the `<video>` element
  every 500 ms and posts JSON as a raw message.
- `application.Options.RawMessageHandler` receives it with `OriginInfo`.

Data obtained: title, artist, album, cover URL, duration, position, playing
state and Media Session playback state. Measured rate: 2 messages per second,
song changes are visible in under 1 second.

Options B (MPRIS) and C (local HTTP server) were not needed. `playerctl -l`
showed no MPRIS player from WebKitGTK, only an unrelated browser.

### ExecJS is gated on the Wails runtime

`WebviewWindow.ExecJS` queues scripts until the Wails runtime sends
`wails:runtime:ready`. A window that directly loads an external URL never loads
that runtime, so ExecJS silently does nothing.

Workaround used: the hidden window first loads the local frontend (runtime
becomes ready), then navigates to YouTube Music with `SetURL`. The
`runtimeLoaded` flag is not reset on navigation, so ExecJS works afterwards.

### OriginInfo on Linux is incomplete

In Wails v3.1.0, `linux_cgo.go` fills only `OriginInfo.Origin`, and it contains
the full page URI, not a bare origin. `TopOrigin` is empty and `IsMainFrame` is
always `false` on Linux.

Validation used instead:

- the message must come from the same window instance as the hidden YT window
- the URI is parsed and must be `https` with host `music.youtube.com`
- message size is capped at 64 KiB
- a random per-session token is embedded in the injected script and checked in
  constant time, so unrelated frames cannot forge messages
- JSON shape is validated before use

Frame identity cannot be checked on Linux yet. A same-window child frame could
still send raw messages, which is why the token matters. This should be raised
upstream.

## Stability run

10 minutes (615 s) of continuous playback with the probe running: 1214 state
messages, average 1.97 messages per second, maximum gap 2 s. The only gap above
1 s happened exactly at a track transition (one song ended and the next one
started). No disconnects, no rejected messages, no crashes. Data rate is stable
at the 500 ms polling interval.

## E3: controls

Selectors verified from a real DOM scan, not guesses:

| Action | Selector |
| --- | --- |
| Play/pause | `#play-pause-button` |
| Next | `ytmusic-player-bar yt-icon-button.next-button` |
| Previous | `ytmusic-player-bar yt-icon-button.previous-button` |

Clicking the host custom element alone did nothing. Clicking the inner
`button` element works. Keyboard shortcuts (`space`, `shift+n`, `shift+p`) are
kept only as a fallback when the click has no effect. Verified state changes:
paused `false -> true -> false`, next and previous both changed the track title.

## E4: show/hide

`WebviewWindow.Show()`, `Hide()` and `Focus()` work from Go. YouTube Music
keeps playing while hidden.

## E5: origin isolation

From the YouTube Music page:

- `typeof window.go` is `undefined`, no binding namespace is exposed.
- `window._wails` exists but only exposes `flags`, `invoke` and `environment`.
- Binding calls use HTTP to `window.location.origin + "/wails/runtime"`, so from
  YouTube Music they would target `music.youtube.com`, not the Go backend.
- `window._wails.invoke` can post reserved `wails:` messages (for example
  `wails:event:emit:`). It cannot invoke bound services, but this surface should
  be reviewed upstream.

## exFAT workspace

The repo sits on exFAT, which cannot create symlinks. npm fails with EPERM when
creating `node_modules/.bin`. Workaround: `bin-links=false` in
`frontend/.npmrc`, and package scripts call binaries through
`node node_modules/.../bin/...` directly. Go and Wails builds are unaffected.

## Packages installed on the system

`libgtk-4-dev`, `libwebkitgtk-6.0-dev`, `playerctl` (installed by the project
owner via apt, because sudo requires a password).

## Open items

- Persistent cookie storage for login (P0 blocker, needs a Wails patch).
- Frame identity in OriginInfo is not available on Linux.
- MPRIS from WebKitGTK is not published, so the island must talk to the Go
  backend over D-Bus instead of relying on MPRIS.
- YouTube DOM selectors can change at any time, keep them in one place.
