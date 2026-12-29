# Marketplace Tema GreatLyric

Folder ini adalah index resmi tema komunitas. Aplikasi membaca
`index.json` dari repo ini lewat raw GitHub (HTTPS).

## Cara menambahkan tema

1. Buat file tema:
   - tema aplikasi `.gltheme` (format versi 1, JSON). Contoh variabel yang
     diizinkan ada di allowlist tema aplikasi, nilai CSS tidak boleh
     mengandung `url(`, `expression(`, titik koma, atau karakter berbahaya.
   - tema lirik `.rics` Better Lyrics/Braccato, dengan atribusi upstream
     dan lisensi yang jelas di header file.
2. Taruh file di `marketplace/themes/<id>.gltheme` atau
   `frontend/public/rics/<id>.rics` lewat pull request, lalu daftarkan
   field `kind` (`app` default, atau `lyric`) di index.
3. Tambahkan entry di `index.json`:
   - `id` harus sama dengan id di dalam file dan unik.
   - `downloadUrl` harus HTTPS dan menunjuk ke file tema yang sesuai
     `kind` (raw GitHub sangat disarankan).
   - `license` wajib diisi. Tema tanpa lisensi yang jelas tidak
     diterima, sama seperti tema yang menjiplak karya orang lain
     tanpa izin.
4. Naikkan `version` setiap ada perubahan isi tema. Aplikasi
   memakai versi untuk menawarkan pembaruan.

## Takedown

Maintainer dapat menarik tema dengan menambahkan entry ke `takedowns`
berisi `id` dan `reason`. Aplikasi akan menandai tema tersebut
sebagai telah ditarik dan menolak pemasangan ulang. Alasan takedown
terbuka untuk ditinjau di index.

## Catatan lisensi

Sebelum marketplace dibuka untuk umum, ketentuan lisensi tema
komunitas di folder ini adalah syarat aktifnya fitur. Tema di luar
repo ini (misalnya dari URL pribadi) tidak pernah diunduh oleh
aplikasi; hanya URL dari index di repo ini yang dipakai.

## Tema lirik bawaan yang terdaftar

Empat tema lirik Better Lyrics berikut sudah terdaftar di index dan
sudah termasuk di aplikasi:
`default`, `material-pulse`, `material-pulse-timeline`, dan `sunset-fm`.
Pemasangan dari Pasar Tema menyimpannya ke store tema lirik; tema bawaan
yang sama juga bisa langsung diaktifkan dari Settings.
