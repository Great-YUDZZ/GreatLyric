import { useEffect, useRef, useState } from "react";
import * as PlayerService from "../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import { Background } from "./components/Background";
import { AccountView } from "./components/AccountView";
import { HomeView } from "./components/HomeView";
import { LyricsView } from "./components/LyricsView";
import { PlaylistView } from "./components/PlaylistView";
import { Sidebar, type View } from "./components/Sidebar";
import { TitleBar } from "./components/TitleBar";
import { usePlayer } from "./hooks/usePlayer";
import { usePlaylistContents } from "./hooks/usePlaylistContents";
import { useTheme } from "./hooks/useTheme";
import type { Playlist } from "./types";

export default function App() {
  const { palette } = useTheme();
  const { player, lyrics, positionSec, getPosition, offsetMs, changeOffset, seek } = usePlayer();
  const [view, setView] = useState<View>("home");
  const [selectedPlaylist, setSelectedPlaylist] = useState<Playlist | null>(null);
  const contents = usePlaylistContents(selectedPlaylist?.id ?? null);
  const [sidebarOpen, setSidebarOpen] = useState(() => localStorage.getItem("gl-sidebar") !== "closed");
  const hadSong = useRef(false);

  useEffect(() => {
    localStorage.setItem("gl-sidebar", sidebarOpen ? "open" : "closed");
  }, [sidebarOpen]);

  // Jump to the lyrics screen when a song starts, but keep manual navigation
  // (for example while browsing a playlist).
  useEffect(() => {
    const hasSong = Boolean(player?.title);
    if (hasSong && !hadSong.current && view === "home") {
      setView("lyrics");
    }
    hadSong.current = hasSong;
  }, [player?.title, view]);

  // Tell the backend which screen is visible so it emits the right palette.
  useEffect(() => {
    void PlayerService.SetView(view === "lyrics" || view === "playlist" ? "lyrics" : "home");
  }, [view]);

  const openYouTube = () => void PlayerService.ShowYouTubeMusic();
  const playPause = () => void PlayerService.PlayPause();
  const openPlaylistByID = (id: string, name: string) => {
    setSelectedPlaylist({ id, name } as Playlist);
    setView("playlist");
    void PlayerService.PlayPlaylist(id);
  };
  const openPlaylist = (playlist: Playlist) => openPlaylistByID(playlist.id, playlist.name);

  return (
    <div className="relative flex h-full flex-col">
      <Background url={palette.background} />
      <div className="relative z-10 flex h-full flex-col">
        <TitleBar title={player?.title ?? ""} artist={player?.artist ?? ""} onToggleSidebar={() => setSidebarOpen((open) => !open)} />
        <div className="flex min-h-0 flex-1 gap-5 px-5 pb-5">
          <div className={`shrink-0 overflow-hidden transition-[width] duration-300 ${sidebarOpen ? "w-[240px]" : "w-0"}`}>
            <Sidebar view={view} onNavigate={setView} onOpenPlaylist={openPlaylist} selectedID={selectedPlaylist?.id} />
          </div>
          <main className="min-h-0 min-w-0 flex-1">
            {view === "home" ? (
              <HomeView
                player={player}
                lyrics={lyrics}
                onOpenYouTube={openYouTube}
                onShowLyrics={() => setView("lyrics")}
                onPlayPause={playPause}
              />
            ) : view === "playlist" ? (
              <PlaylistView
                playlist={selectedPlaylist}
                contents={contents}
                player={player}
                onPlayAll={() => selectedPlaylist && void PlayerService.PlayPlaylist(selectedPlaylist.id)}
                onPlayItem={(videoID) => selectedPlaylist && void PlayerService.PlayPlaylistItem(videoID, selectedPlaylist.id)}
              />
            ) : view === "account" ? (
              <AccountView onOpenPlaylist={openPlaylistByID} />
            ) : (
              <LyricsView
                player={player}
                lyrics={lyrics}
                positionSec={positionSec}
                getPosition={getPosition}
                offsetMs={offsetMs}
                onChangeOffset={(delta) => void changeOffset(delta)}
                onSeek={seek}
                onPlayPause={playPause}
                onNext={() => void PlayerService.Next()}
                onPrevious={() => void PlayerService.Previous()}
                onOpenYouTube={openYouTube}
              />
            )}
          </main>
        </div>
      </div>
    </div>
  );
}
