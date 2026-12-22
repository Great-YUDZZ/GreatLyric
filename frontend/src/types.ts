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

/** Account playlist from the YouTube Data API. */
export interface AccountPlaylist {
  id: string;
  title: string;
  description?: string;
  itemCount: number;
  coverUrl: string;
  itemCovers?: string[];
}
