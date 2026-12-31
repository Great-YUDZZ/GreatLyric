import { useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import * as PlayerService from "../../bindings/github.com/Great-YUDZZ/GreatLyric/internal/player/service";
import type { QueueSnapshot } from "../types";

const EMPTY: QueueSnapshot = { playlistId: "", active: false, currentIndex: -1, edited: false, repeat: 0, entries: [] };

/** useQueue follows the backend-owned session queue. */
export function useQueue() {
  const [queue, setQueue] = useState<QueueSnapshot>(EMPTY);

  useEffect(() => {
    let alive = true;
    (PlayerService.GetQueue() as unknown as Promise<QueueSnapshot>)
      .then((q) => {
        if (alive && q) setQueue(q);
      })
      .catch(console.error);
    const off = Events.On("queue:changed", (ev: any) => {
      if (alive) setQueue((ev?.data ?? ev) as QueueSnapshot);
    });
    return () => {
      alive = false;
      off();
    };
  }, []);

  return queue;
}
