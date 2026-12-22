# Privacy Policy

GreatLyric is a local desktop application for Debian and Windows. It does not
run a server and does not send data to the developer.

## Data stored on your device

- Playlist names and IDs, lyric offsets, and settings, stored as JSON under
  `~/.local/share/greatlyric` (Linux) or the equivalent app data folder on
  Windows.
- Cached lyrics and images under `~/.cache/greatlyric` (Linux).
- A Google OAuth token under `~/.local/share/greatlyric/google-token.json`,
  created only when you connect your Google account. The token is stored with
  owner-only permissions.

## Data sent to third parties

- Lyrics requests go to LRCLIB (lrclib.net).
- Album art and playback happen through YouTube Music in an embedded webview,
  subject to Google's own policies.
- If you connect your Google account, GreatLyric uses the YouTube Data API v3
  with the `youtube.readonly` scope to list your playlists. This requires an
  OAuth client that you create in your own Google Cloud project.

The developer of GreatLyric receives no data and has no analytics.

## Removing your data

Delete the folders above, and revoke GreatLyric's access at
https://myaccount.google.com/permissions if you connected your account.

## Contact

Open an issue at https://github.com/Great-YUDZZ/GreatLyric.
