import type { State } from "../bindings/github.com/Great-YUDZZ/GreatLyric/internal/ytm/models";
import type { Result, Line } from "../bindings/github.com/Great-YUDZZ/GreatLyric/internal/lyrics/models";
import type { Palette } from "../bindings/github.com/Great-YUDZZ/GreatLyric/internal/theme/models";
import type { Playlist } from "../bindings/github.com/Great-YUDZZ/GreatLyric/internal/store/models";
import type { PlaylistContents } from "../bindings/github.com/Great-YUDZZ/GreatLyric/internal/ytm/models";

export type PlayerState = State;
export type LyricsResult = Result;
export type LyricLine = Line;
export type ThemePalette = Palette;
export type { Playlist, PlaylistContents };

/** A .gltheme theme document (M6). */
export interface ThemeDocument {
  format: number;
  id: string;
  name: string;
  author?: string;
  version?: string;
  license?: string;
  vars: Record<string, string>;
  builtin?: boolean;
  readOnly?: boolean;
  updatedAt?: string;
}

/** Lightweight theme listing entry. */
export interface ThemeSummary {
  id: string;
  name: string;
  author?: string;
  version?: string;
  license?: string;
  builtin?: boolean;
  readOnly?: boolean;
  updatedAt?: string;
}

/** Active custom theme state from the backend. Active=false means the
 *  dynamic wallpaper/cover palette drives colors. */
export interface ThemeState {
  id: string;
  active: boolean;
  vars: Record<string, string>;
}

/** One entry of the editable session queue (backend-owned playback order). */
export interface QueueEntry {
  id: string;
  videoId: string;
  title: string;
  artist: string;
  durationSec: number;
}

/** Full queue state emitted by the backend. Entries after currentIndex
 *  (or all entries when it is -1) are the upcoming songs. */
export interface QueueSnapshot {
  playlistId: string;
  active: boolean;
  currentIndex: number;
  edited: boolean;
  entries: QueueEntry[];
}

/** Account playlist from the YouTube Data API. */
export interface AccountPlaylist {
  id: string;
  title: string;
  description?: string;
  itemCount: number;
  coverUrl: string;
  itemCovers?: string[];
}
