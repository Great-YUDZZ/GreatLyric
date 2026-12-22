# Phase 4 findings: playlists, account integration and playlist views

Date: 2026-12-22
Status: done (owner: "cukup untuk fase 4")

## What was built

Playlists:

- `internal/store/playlists.go`: saved playlists as `{id, name}` in
  `playlists.json`, with add (upsert by ID), rename, delete, name trimming and
  a length limit, atomic writes.
- `internal/ytm/playlist.go`: `ParsePlaylistID` accepts a raw ID or a
  YouTube/YouTube Music link. Only known hosts are allowed and only the
  extracted ID is ever used to build a URL.
- `internal/ytm`: `PlayPlaylist` opens the playlist page briefly so its contents
  can be scanned, then starts playback. `PlayVideo` plays one item inside a
  playlist. Closing the YT window only hides it.
- `internal/player`: playlist CRUD commands, `playlist:contents` events, a
  playlist contents cache, and account commands.
- Frontend: sidebar playlist management (add link, rename, delete with inline
  confirm), a Playlist view with a mosaic cover and track list, and an Account
  YouTube view styled after YouTube Music's Koleksi page.

Google account integration:

- `internal/google/google.go`: OAuth 2.0 loopback flow with PKCE in the system
  browser, token store with 0600 permissions, and YouTube Data API
  `playlists.list` plus `playlistItems.list`.
- Client credentials live in `~/.config/greatlyric/google.json`, token in
  `~/.local/share/greatlyric/google-token.json`. Neither is in the repo.
- The OAuth app is published (In production), so refresh tokens do not expire
  after 7 days. Google still shows the "unverified app" warning because the
  `youtube.readonly` scope is sensitive. That warning is expected for personal
  use.
- `playlists.list` gives the account playlists, `playlistItems.list` gives up
  to four item thumbnails per playlist so the UI can rebuild the 2x2 mosaic
  YouTube Music uses for generated covers.

## Decisions

- Playlist contents are scanned from the playlist page DOM in the hidden
  webview. The YouTube Data API only exposes metadata, playback stays in the
  webview, so scraping keeps one source of truth for playback. It is fragile
  and the selectors live in `probeJS`.
- Account playlists and manually saved playlists share one sidebar list,
  deduplicated by ID. Manual entries keep rename/delete; account-only entries
  do not.
- Inline YouTube video embeds are impossible from the `wails://` origin, so
  the video feature was dropped. Account covers use API thumbnails instead.

## Verification

- `go test ./...` passes: playlists store, playlist ID parser, Google API
  client with a fake server, plus earlier packages.
- `npm test` passes: 19 frontend tests.
- `wails3 build` passes.
- Manual: account playlists appear in the sidebar and Account view after
  connecting Google, covers show as mosaics, playback starts from the hidden
  window, and the playlist view lists the scanned tracks.

## Known limits

- Playlist contents depend on the YouTube Music DOM. A site change can break
  the scan; the playlist still plays.
- The account view needs `google.json` and one browser consent. A second
  Google account means re-authorizing.
- OAuth verification is not done, so the consent warning stays. Under 100
  users that is fine.
- Every playlist cover mosaic costs one extra API call. Quota is 10.000 units
  per day, so this is fine for personal use.

## Next

Fase 5: the dynamic island (GNOME Shell extension over D-Bus on Debian, a
frameless Wails window on Windows).
