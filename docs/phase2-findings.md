# Phase 2 findings: UI, theme engine and app shell

Date: 2026-12-22
Status: passed (manual visual checks by the project owner)

## What was built

Frontend (`frontend/src`), rebuilt from the Stitch GreatLyric Glass design, not
copied from `code.html`:

- Tailwind CSS v4 through `@tailwindcss/vite`
- Fonts bundled locally with @fontsource: Mulish, Instrument Sans, Source Code Pro
- Components: `Background` (cross-fading wallpaper/cover layers), `TitleBar`
  (custom frameless window controls), `Sidebar`, `HomeView`, `LyricsView`,
  `LyricsStage`, `AlbumCard`, `PlayerDock`
- Hooks: `usePlayer` (event subscription plus position interpolation) and
  `useTheme` (dynamic hue, automatic contrast)
- Pure helpers with Vitest tests: `positionAt` and `findActiveLine`
- One glass theme: the hue follows the wallpaper on Home and the album cover on
  the lyrics screen. Text switches between light and dark from the image
  luminance, so a bright wallpaper does not hide white text.

Backend:

- `internal/ytm`: hidden YouTube Music window, validated raw message channel,
  controls, close-to-hide behaviour
- `internal/player`: backend hub. Owns player state, lyrics and theme selection
  per view, exposes commands and a snapshot to the UI
- `internal/theme`: dominant hue extraction, mean luminance, GNOME wallpaper
  lookup (including XML slideshow descriptors), cover download, background
  encoding as JPEG data URLs
- `main.go`: Wails app wiring, main window, single instance lock, bootstrap page

## Key findings and fixes

1. **Wails events are wrapped.** The JS callback receives a `WailsEvent`
   (`{ name, data, ... }`), not the payload. Reading `event.title` gave
   `undefined` while Go clearly had the title. The UI must use `event.data`.
   This was the root cause of the UI never updating.
2. **ExecJS waits for the Wails runtime.** A window that loads an external URL
   directly never becomes ready, so injected scripts queue forever. The hidden
   window first loads a local bootstrap page, then navigates.
3. **The bootstrap page must announce readiness.** An empty page does not import
   the runtime, so it never sends `wails:runtime:ready`. The page now calls
   `window._wails.invoke('wails:runtime:ready')` once the bridge exists.
4. **The hidden window must not run the React app.** Loading the normal
   frontend in the hidden window created a second React instance that also
   called `SetView("home")` and overwrote the real UI's theme selection.
5. **Theme source follows the view, not just the song.** Home always uses the
   wallpaper palette, the lyrics screen uses the cover palette (falling back to
   the wallpaper). The backend keeps both and emits the matching one.
6. **Wallpaper changes are live.** A 3 second watcher re-reads
   `org.gnome.desktop.background` and recomputes only when the path changes.
7. **Close hides, quit closes.** Closing the YouTube Music window hides it so
   playback and the "Open YouTube Music" button keep working. Quitting the app
   sets an allow-close flag so the hidden window really closes.
8. **Single instance.** A second launch focuses the existing window instead of
   starting another app and another hidden player.
9. **exFAT workspace.** npm cannot create `node_modules/.bin` symlinks.
   `bin-links=false` in `frontend/.npmrc` and scripts that call binaries through
   node directly fix it.
10. **Window dragging on Linux.** `--wails-non-client-region: caption` is a
    no-op on Linux (`setNonClientHitTestRegions` does nothing). Dragging uses
    the `--wails-draggable: drag` mechanism instead, which goes through the
    native `startDrag`. Edge resizing works through `wails:resize:<edge>`.
11. **Video embed is blocked from `wails://`.** A plain YouTube iframe shows
    error 153 because the custom scheme origin is not an acceptable referer.
    No Google Cloud project or API key is needed for a normal embed. A
    dedicated window loading the YouTube watch page was tried and rejected by
    the project owner, so the video option was removed for now.
12. **Lyric style ported from constellation-lyrics.** The "Lines" renderer
    there uses centered lines with distance-based blur, opacity and scale, an
    active underline, 500 ms row transitions and a 680 ms scroll. We
    reimplemented that in `LyricsStage` without GSAP. Rows are memoised so the
    5 Hz position updates do not re-render all of them, and the blur is not
    transitioned because animating it on many rows is the main jank source.
13. **Smooth clock and optimistic seek, ported from constellation-lyrics.**
    Their `useClockSync` keeps the position in a ref, advances it every frame
    and slews toward backend snapshots (22% of the drift, hard reset only above
    0.45 s). Our `usePlayer` now does the same. Clicking a lyric writes the
    target into the clock before calling `Seek`, so the active line changes
    immediately, and stale snapshots are ignored for 1.2 s after a seek. The
    scroll itself is a 360 ms requestAnimationFrame tween with ease-out.

## Verification

- `go test ./...` passes (lyrics, store, theme)
- `npm test` passes (8 frontend tests)
- `wails3 build` succeeds
- Manual: player state reaches the UI, lyrics line follows the song, controls
  (pause/play, next, previous) work, theme changes when the wallpaper changes,
  closing and reopening YouTube Music works, second launch focuses the first.

## Known limits

- Contrast is decided by a luminance threshold (0.45), not a full WCAG
  calculation. Extreme wallpaper/cover combinations are worth re-checking.
- Cover art URLs come from Media Session artwork. If YouTube changes that,
  covers fall back to the wallpaper palette.
- The video window loads the YouTube watch page. The embedded player is
  rejected from the `wails://` origin, so it cannot be shown inline. Inline
  video needs either a different UI origin or stream extraction, which is out
  of scope.
- `videoId` comes from the page player data (`getVideoData`) with URL and link
  fallbacks. If YouTube changes that API, the video button can point at the
  wrong clip.
- Wallpaper lookup is GNOME-only for now. Windows support is planned.
- The bootstrap URL is `wails://localhost/yt-bootstrap`, which is the production
  asset origin. Development mode with the Vite server needs a follow-up check.

## Next

Fase 4: playlists from links, persisted JSON and sidebar list. Fase 5: GNOME
island extension over D-Bus. The full library-style Home screen from Stitch is
still deferred.
