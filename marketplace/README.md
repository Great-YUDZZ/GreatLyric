# Marketplace Tema GreatLyric

Folder ini adalah index resmi tema komunitas. Aplikasi membaca
`index.json` dari repo ini lewat raw GitHub (HTTPS).

## Cara menambahkan tema

1. Buat file `.gltheme` (format versi 1, JSON). Contoh variabel yang
   diizinkan ada di allowlist tema aplikasi, nilai CSS tidak boleh
   mengandung `url(`, `expression(`, titik koma, atau karakter berbahaya.
2. Taruh file di `marketplace/themes/<id>.gltheme` lewat pull request.
3. Tambahkan entry di `index.json`:
   - `id` harus sama dengan id di dalam file dan unik.
   - `downloadUrl` harus HTTPS dan menunjuk ke file `.gltheme`
     (raw GitHub sangat disarankan).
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
