import { useEffect, useState } from "react";

interface Layer {
  id: number;
  url: string;
}

/** Background cross-fades between wallpaper and cover art layers. */
export function Background({ url }: { url?: string }) {
  const [layers, setLayers] = useState<Layer[]>([]);

  useEffect(() => {
    if (!url) return;
    setLayers((prev) => [...prev.slice(-1), { id: Date.now(), url }]);
  }, [url]);

  return (
    <div className="pointer-events-none fixed inset-0 overflow-hidden" aria-hidden="true">
      {layers.map((layer, i) => (
        <div
          key={layer.id}
          className={`bg-layer ${i === layers.length - 1 ? "bg-layer-enter" : ""}`}
          style={{ backgroundImage: `url(${layer.url})` }}
        />
      ))}
      <div className="bg-tint" />
    </div>
  );
}
