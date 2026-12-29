/*
 * GreatLyric host shim for adapted Better Lyrics modules (GPL-3.0-only).
 * Replaces browser-extension APIs with the desktop Wails host contract.
 */
const MESSAGES: Record<string, string> = {
  lyrics_accelerationOff: "Renderer Braccato tidak tersedia di WebView ini. Lirik tetap ditampilkan dengan renderer bawaan.",
  lyrics_accelerationOffHintChromium: "Aktifkan akselerasi perangkat keras/WebGPU di WebKitGTK bila tersedia.",
  lyrics_accelerationOffHintFirefox: "Aktifkan akselerasi perangkat keras bila tersedia.",
  lyrics_accelerationOffHintEdge: "Aktifkan akselerasi perangkat keras bila tersedia.",
  lyrics_accelerationOffAlreadyOn: "Bila akselerasi sudah aktif, GreatLyric akan memakai renderer DOM bawaan.",
};

export function t(key: string): string {
  return MESSAGES[key] ?? key;
}
