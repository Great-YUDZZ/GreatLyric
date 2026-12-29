/*
 * GreatLyric host shim for adapted Better Lyrics modules (GPL-3.0-only).
 * Replaces browser-extension APIs with the desktop Wails host contract.
 */
export async function requestPageFont(_id: string): Promise<string | null> {
  return null;
}
