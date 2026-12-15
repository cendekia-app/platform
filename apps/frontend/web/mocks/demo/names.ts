/**
 * Word lists for synthetic Indonesian names. A name is a given name plus a family name, so the lists stay short while
 * a tenant of two thousand pupils rarely repeats a full name. No list holds a real person's name.
 */
const words = (list: string) => list.split(" ");

export const femaleNames = words(
  "Aisyah Alya Annisa Aulia Azzahra Citra Dewi Dinda Fitri Hana Intan Kirana Laras Maya Mutiara " +
    "Nabila Nadia Najwa Nisa Nur Putri Rania Ratna Salsabila Sari Shafa Siti Syifa Tiara Wulan",
);

export const maleNames = words(
  "Adi Agus Ahmad Arkan Asep Bagas Bambang Bima Daffa Dedi Dimas Fajar Farhan Galih Hafiz Hendra " +
    "Ilham Iqbal Joko Malik Naufal Rafi Raka Rizky Satria Taufik Ujang Wahyu Yusuf Zaki",
);

export const familyNames = words(
  "Anggraini Ardiansyah Firmansyah Gunawan Hakim Hasanah Hermawan Hidayat Komara Kurnia Kusnadi " +
    "Kusuma Lestari Maharani Maulana Mustofa Nugraha Nuraini Permana Pratama Rahmawati Ramadhan " +
    "Safitri Saputra Setiawan Sobari Sulaeman Supriatna Suryana Wiguna Wijaya Yulianti",
);
