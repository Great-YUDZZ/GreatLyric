# GreatLyric

Lirik sinkron yang bergulir untuk YouTube Music di desktop. Dibangun ringan dengan Wails v3, memakai webview bawaan sistem, tanpa Electron.

Repo: https://github.com/Great-YUDZZ/GreatLyric

Status: Fase 0 selesai (pondasi terbukti di Debian 13). Berikutnya lirik, UI, playlist, dan island.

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
| Framework | Wails v3.1.0 (dengan patch cookie persistence) |
| Backend | Go |
| UI | React, TypeScript, Tailwind CSS |
| Lirik | LRCLIB |
| Penyimpanan | File JSON lokal |

## Prasyarat pengembangan

- Debian 13 (trixie) dengan GNOME, atau distro Linux lain dengan GTK4 dan WebKitGTK 6.0
- Go 1.26 atau lebih baru
- Node.js dan npm
- CLI Wails v3

Paket sistem yang dibutuhkan:

```
sudo apt install libgtk-4-dev libwebkitgtk-6.0-dev
```

Opsional untuk kontrol pemutar eksternal: `playerctl`.

## Build

1. Install CLI Wails v3:
   ```
   go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
   ```
2. Install dependency frontend:
   ```
   cd frontend && npm install && cd ..
   ```
3. Build aplikasi:
   ```
   wails3 build
   ```
4. Jalankan:
   ```
   ./bin/greatlyric
   ```

Catatan: `go.mod` memakai Wails dari fork ber-patch di https://github.com/Great-YUDZZ/wails (tag `v3.1.0-greatlyric.1`) karena upstream belum menyediakan penyimpanan cookie WebKitGTK di Linux. Detailnya di [docs/phase0-findings.md](docs/phase0-findings.md).

## Struktur

```
main.go               wiring Wails, jendela utama, single instance
internal/ytm/         jendela YT tersembunyi, saluran data, kontrol
internal/player/      hub backend: state, lirik, tema per layar, command UI
internal/lyrics/      klien LRCLIB, parser LRC, pembersih judul, cache, baris aktif
internal/store/       offset lirik dan playlist tersimpan (JSON)
internal/google/      OAuth Google dan YouTube Data API untuk playlist akun
internal/theme/       rona dominan, luminance, wallpaper GNOME, sampul
cmd/lyricprobe/       harness uji manual lirik
frontend/src/         UI React: components/, hooks/, lib/
gnome-extension/      menyusul: island GNOME Shell
docs/                 catatan tiap fase
build/                konfigurasi build Wails
```

## Dokumentasi

- [docs/phase0-findings.md](docs/phase0-findings.md): hasil eksperimen Fase 0, saluran data, kontrol, keamanan, dan patch cookie.
- [docs/phase1-findings.md](docs/phase1-findings.md): pipeline lirik, test, dan hasil uji LRCLIB.
- [docs/phase2-findings.md](docs/phase2-findings.md): UI, theme engine, app shell, dan jebakan integrasi Wails.
- [docs/phase4-findings.md](docs/phase4-findings.md): playlist, integrasi akun Google, dan tampilan playlist.

## Lisensi

GPL-3.0. Lihat [LICENSE](LICENSE) dan [NOTICE](NOTICE) untuk atribusi pihak ketiga, termasuk port tema lirik Better Lyrics `.rics` dan komponen Braccato yang dipakai di bawah GPL-3.0/MIT sesuai `third_party/braccato/README.md`.

## Catatan

GreatLyric bukan produk resmi YouTube atau Google, dan tidak berafiliasi dengan keduanya. Aplikasi ini memutar YouTube Music lewat webview seperti browser biasa.
