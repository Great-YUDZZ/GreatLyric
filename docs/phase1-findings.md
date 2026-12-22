# Phase 1 findings: lyrics pipeline

Date: 2026-12-22
Status: passed

## What was built

- `internal/lyrics`
  - `types.go`: `Line`, `Track`, `Result`, statuses `synced`, `plain_only`, `not_found`
  - `lrc.go`: LRC parser with multiple timestamps per line, fractional variants (`[mm:ss]`, `[mm:ss.x]`, `[mm:ss.xx]`, `[mm:ss.xxx]`, colon fraction), metadata tags ignored, enhanced LRC word timestamps stripped, empty lines dropped, result sorted
  - `clean.go`: title cleaner (official video/audio/lyrics/visualizer, HD/4K tags, "- Topic") and artist cleaner. `feat.` and `(Remix)` are kept on purpose because they identify the track on LRCLIB
  - `active.go`: binary search for the active line, with offset applied before the search
  - `cache.go`: JSON file cache keyed by SHA-256 of lowercased title, artist and rounded duration
  - `client.go`: LRCLIB client with User-Agent, `/api/get` first, `/api/search` fallback choosing the synced result with the closest duration, 2 MiB response cap, 404 mapped to not found
- `internal/store`: per-song offset in milliseconds, persisted as JSON with atomic write
- `cmd/lyricprobe`: manual harness to look up a song and print the active line
- `lyrics_integration.go`: the probe app now fetches lyrics on song change and logs the active line. The song key is re-checked after the HTTP await so a slow old response cannot overwrite a new song

## Tests

`go test ./...` passes:

- LRC parsing: fixture with metadata, repeated timestamps, missing fraction, one and three digit fractions, empty line, word-level timestamp
- Title and artist cleaning: table of decorations, remix and feat kept
- Active line: boundaries, empty list, offset, and a simulated 500 ms event tick proving a line activates at most 500 ms after its timestamp
- Cache: round trip, case and duration normalisation, corrupt file ignored, keys differ per track
- Client: title cleaning before lookup, User-Agent header, cache hit sends no new request, search fallback picks the closest synced record, not found, plain only
- Offsets: persist across reload, case-insensitive key, zero removes, negative values

## Real-world check (LRCLIB)

11 songs queried, covering English, Indonesian and a live version:

| Song | Result |
| --- | --- |
| Pilihanku, Maliq & d'Essentials | synced, 38 lines |
| Mendarah, Nadin Amizah | synced, 33 lines |
| Berpayung Tuhan, Nadin Amizah | synced, 21 lines |
| Bohemian Rhapsody, Queen | synced, 50 lines |
| Shape of My Heart, Sting | synced, 35 lines |
| Blinding Lights, The Weeknd | synced, 37 lines |
| Hati-Hati di Jalan, Tulus | synced, 37 lines |
| Dan, Sheila On 7 | synced, 47 lines |
| Lathi, Weird Genius | synced, 24 lines |
| Shape of My Heart (Live), Sting | synced, 38 lines |
| SONG BRERONG, AA RAKA SIDAN | not found, handled gracefully |

Second lookup of a cached song returned `source=cache` in 0 ms.

Playback check: with "Mendarah" playing, active lines logged in order, for example
`[28.85] Bagaikan jiwa yang terpisah` then `[34.54] Mati enggan, hidup pun susah`.
The project owner confirmed they match the sung lines, so the active line is
correct within the 500 ms event interval.

## Notes and limits

- Matching depends on title, artist and duration. The clean title retry and the search fallback cover common YouTube decorations and duration drift.
- A song missing from LRCLIB shows `not_found` while playback continues, as required.
- The offset is stored but no UI exists yet to change it, that comes with the player UI.
- Worst-case line switch delay is 500 ms because the player state arrives twice per second. The UI phase will interpolate between events, which keeps the switch at or below that bound.

## Next

Fase 2: React UI built from the Stitch design, lyrics stage with focus animation, sidebar, player dock, dark and light theme.
