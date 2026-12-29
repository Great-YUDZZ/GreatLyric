# Braccato / Better Lyrics third-party components

GreatLyric uses the open-source components below, unmodified except where
noted. Full license texts ship with the packages in `node_modules` at build
time; this directory records provenance so the corresponding source can
always be found.

| Component | Version | License | Source |
| --- | --- | --- | --- |
| `@braccato/theme-compiler` | 0.1.0-beta.8 | GPL-3.0-only | https://github.com/better-lyrics/braccato (packages/theme-compiler) |
| `@braccato/core` | 2.0.0-beta.46 | MIT | https://github.com/better-lyrics/braccato (packages/core-rs) |
| `@braccato/types` | 1.2.0-beta.0 | MIT | https://github.com/better-lyrics/braccato |
| `rics` | 0.3.22 | MIT | https://github.com/better-lyrics/rics |

Better Lyrics extension code adapted in `frontend/src/rics/`:
`compile.ts`, `program.ts`, and `state.ts` come from
https://github.com/better-lyrics/better-lyrics (`src/core/lyricsTheme/`),
distributed under GPL-3.0. They are adapted to GreatLyric's Wails/WebKitGTK
host with the modifications listed in each file header.

To obtain the corresponding source of the bundled binaries: clone the
braccato repository at the matching release tag, or download the exact
npm tarballs listed in the lockfile origins (`package-lock.json`).
Generated WASM in `node_modules` is rebuilt from that public source.

Pinned upstream commits (verified 2026-12-29):
- better-lyrics/better-lyrics @ a47dc4972146 (master, for .rics sources and
  lyricsTheme modules)
Packages are consumed from npm at the exact versions above; the npm
tarballs carry integrity hashes in frontend/package-lock.json.
