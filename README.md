# GreatLyric

Lirik sinkron yang bergulir untuk YouTube Music di desktop. Dibangun ringan dengan Wails v3, memakai webview bawaan sistem, tanpa Electron.

Status: tahap awal pengembangan, sedang membuktikan pondasi di Fase 0.

## Fitur yang direncanakan

- YouTube Music berjalan di jendela tersembunyi, login tersimpan
- Lirik bertimestamp dari LRCLIB, baris aktif putih dan baris lain abu-abu
- Kontrol play, pause, next, previous
- Playlist dari link, offset lirik per lagu, cache lirik
- Dynamic island untuk kontrol cepat, ekstensi GNOME Shell di Debian, jendela Wails di Windows
- Tema gelap dan cerah, warna mengikuti sampul lagu atau wallpaper

## Stack

| Bagian | Pilihan |
| --- | --- |
| Framework | Wails v3 |
| Backend | Go |
| UI | React, TypeScript, Tailwind CSS |
| Lirik | LRCLIB |
| Penyimpanan | File JSON lokal |

## Prasyarat pengembangan

- Go 1.26 atau lebih baru
- Node.js dan npm
- CLI Wails v3
- Linux: Debian 13, GTK4, WebKitGTK 6.0, GStreamer (good, bad, libav)

## Build

Instruksi build akan diisi setelah scaffold Wails v3 selesai.

## Lisensi

GPL-3.0. Lihat [LICENSE](LICENSE).

## Catatan

GreatLyric bukan produk resmi YouTube atau Google, dan tidak berafiliasi dengan keduanya. Aplikasi ini memutar YouTube Music lewat webview seperti browser biasa.
