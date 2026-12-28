SALINAN DATA SEKOLAH

Arsip ini berisi catatan sekolah yang tersimpan di Cendekia pada satu waktu yang sama.
Simpan di tempat yang aman. Isinya memuat data pribadi siswa, wali, dan pegawai.

ISI ARSIP
- data/            Satu file CSV untuk setiap jenis data.
- daftar-isi.csv   Daftar file, jumlah baris, dan nama kolomnya.
- manifest.json    Waktu salinan dibuat dan kode SHA-256 setiap file CSV di folder data.

CARA MEMBACA
- Buka file CSV dengan Excel, LibreOffice, atau Google Sheets. Tulisannya memakai UTF-8.
- Kolom yang diawali "ID" menghubungkan satu file dengan file lain. Contoh: "ID siswa" di
  data/nilai.csv sama dengan "ID siswa" di data/siswa.csv.
- Tanggal ditulis tahun-bulan-hari. Waktu ditulis dalam WIB (+07:00).
- Nominal ditulis dalam rupiah tanpa titik.
- NISN dan nomor HP: impor kolomnya sebagai Teks supaya angka 0 di depan tidak hilang.
- Teks yang diawali tanda seperti = atau - diberi tanda petik satu di depannya, supaya tidak
  dijalankan sebagai rumus.

YANG TIDAK ADA DI ARSIP INI
- NIK lengkap. Hanya 4 angka terakhir yang disertakan.
- PIN, kata sandi, dan kode kartu.
- Dokumen asli yang diunggah, seperti scan kartu keluarga.
- Soal, naskah ujian, dan rencana pembelajaran yang belum dibagikan atau dipakai gurunya.
- Akun untuk masuk dan riwayat akses. Riwayat akses diunduh dari menu Log Aktivitas.

SALDO
Sebelum arsip dibuat, Cendekia mencocokkan jurnal, saldo akun, dan mutasi. Arsip tidak dibuat
kalau ada yang tidak cocok.
