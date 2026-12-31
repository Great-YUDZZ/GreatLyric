import { useEffect, useRef, useState } from "react";
import * as PlayerService from "../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import { Background } from "./components/Background";
import { AccountView } from "./components/AccountView";
import { HomeView } from "./components/HomeView";
import { LyricsView } from "./components/LyricsView";
import { MarketplaceView } from "./components/MarketplaceView";
import { PlaylistView } from "./components/PlaylistView";
import { SettingsView } from "./components/SettingsView";
import { Sidebar, type View } from "./components/Sidebar";
import { TitleBar } from "./components/TitleBar";
import { usePlayer } from "./hooks/usePlayer";
import { usePlaylistContents } from "./hooks/usePlaylistContents";
import { useQueue } from "./hooks/useQueue";
import { useCustomTheme } from "./hooks/useCustomTheme";
import { useTheme } from "./hooks/useTheme";
import type { Playlist } from "./types";

export default function App() {
  const { palette } = useTheme();
  const themeState = useCustomTheme();
  const { player, lyrics, positionSec, getPosition, offsetMs, changeOffset, seek } = usePlayer();
  const [view, setView] = useState<View>("home");
  const [selectedPlaylist, setSelectedPlaylist] = useState<Playlist | null>(null);
  const contents = usePlaylistContents(selectedPlaylist?.id ?? null);
  const queue = useQueue();
  const [sidebarOpen, setSidebarOpen] = useState(() => localStorage.getItem("gl-sidebar") !== "closed");
  const [immersive, setImmersive] = useState(false);
  const [cursorHidden, setCursorHidden] = useState(false);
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

  // Keyboard shortcuts: space, arrows, F for immersive, Esc to leave.
  useEffect(() => {
    const isTyping = () => {
      const el = document.activeElement as HTMLElement | null;
      if (!el) return false;
      const tag = el.tagName;
      return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || el.isContentEditable;
    };
    const onKey = (e: KeyboardEvent) => {
      if (isTyping()) return;
      switch (e.key) {
        case " ":
          e.preventDefault();
          void PlayerService.PlayPause();
          break;
        case "ArrowRight":
          e.preventDefault();
          seek(getPosition() + (e.shiftKey ? 10 : 5));
          break;
        case "ArrowLeft":
          e.preventDefault();
          seek(Math.max(0, getPosition() - (e.shiftKey ? 10 : 5)));
          break;
        case "f":
        case "F":
          (document.activeElement as HTMLElement | null)?.blur();
          setImmersive((v) => {
            if (!v) setView("lyrics");
            return !v;
          });
          break;
        case "Escape":
          setImmersive(false);
          break;
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [getPosition, seek]);

  // Native fullscreen follows the immersive mode.
  useEffect(() => {
    void PlayerService.SetFullscreen(immersive);
  }, [immersive]);

  // Auto-hide the cursor after two idle seconds in immersive mode.
  useEffect(() => {
    if (!immersive) {
      setCursorHidden(false);
      return;
    }
    let timer = window.setTimeout(() => setCursorHidden(true), 2000);
    const onMove = () => {
      setCursorHidden(false);
      window.clearTimeout(timer);
      timer = window.setTimeout(() => setCursorHidden(true), 2000);
    };
    window.addEventListener("mousemove", onMove);
    return () => {
      window.removeEventListener("mousemove", onMove);
      window.clearTimeout(timer);
    };
  }, [immersive]);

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
      <div className={`relative z-10 flex h-full flex-col ${cursorHidden ? "cursor-none" : ""}`}>
        {!immersive && (
          <TitleBar title={player?.title ?? ""} artist={player?.artist ?? ""} onToggleSidebar={() => setSidebarOpen((open) => !open)} />
        )}
        <div className={`flex min-h-0 flex-1 ${immersive ? "" : "gap-5 px-5 pb-5"}`}>
          {!immersive && (
            <div className={`shrink-0 overflow-hidden transition-[width] duration-300 ${sidebarOpen ? "w-[240px]" : "w-0"}`}>
              <Sidebar view={view} onNavigate={setView} onOpenPlaylist={openPlaylist} selectedID={selectedPlaylist?.id} />
            </div>
          )}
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
                onPlayAll={() => {
                  if (!selectedPlaylist) return;
                  const first = contents?.items?.find((item) => item.videoId);
                  if (first) {
                    void PlayerService.PlayPlaylistItem(first.videoId, selectedPlaylist.id).catch(console.error);
                  } else {
                    void PlayerService.PlayPlaylist(selectedPlaylist.id).catch(console.error);
                  }
                }}
                onPlayShuffled={() =>
                  selectedPlaylist && void PlayerService.PlayPlaylistShuffled(selectedPlaylist.id).catch(console.error)
                }
                onPlayItem={(videoID) => selectedPlaylist && void PlayerService.PlayPlaylistItem(videoID, selectedPlaylist.id)}
              />
            ) : view === "account" ? (
              <AccountView onOpenPlaylist={openPlaylistByID} />
            ) : view === "settings" ? (
              <SettingsView player={player} themeState={themeState} />
            ) : view === "marketplace" ? (
              <MarketplaceView />
            ) : (
              <LyricsView
                immersive={immersive}
                onExitImmersive={() => setImmersive(false)}
                player={player}
                lyrics={lyrics}
                positionSec={positionSec}
                getPosition={getPosition}
                offsetMs={offsetMs}
                queue={queue}
                onChangeOffset={(delta) => void changeOffset(delta)}
                onSeek={seek}
                onPlayQueueEntry={(entryID) => void PlayerService.PlayQueueItem(entryID).catch(console.error)}
                onRemoveQueueEntry={(entryID) => void PlayerService.RemoveQueueItem(entryID).catch(console.error)}
                onReorderQueue={(entryIDs) => void PlayerService.ReorderQueue(entryIDs).catch(console.error)}
                onResetQueue={() => void PlayerService.ResetQueue().catch(console.error)}
                onShuffleQueue={() => void PlayerService.ShuffleQueue().catch(console.error)}
                onCycleRepeat={() => void PlayerService.CycleRepeat().catch(console.error)}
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
