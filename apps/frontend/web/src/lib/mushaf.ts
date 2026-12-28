import type { Verse } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";

/** Latin name in the ministry's spelling, Arabic name, number of verses. */
const table: readonly (readonly [string, string, number])[] = [
  ["Al-Fatihah", "الفاتحة", 7],
  ["Al-Baqarah", "البقرة", 286],
  ["Ali 'Imran", "آل عمران", 200],
  ["An-Nisa'", "النساء", 176],
  ["Al-Ma'idah", "المائدة", 120],
  ["Al-An'am", "الأنعام", 165],
  ["Al-A'raf", "الأعراف", 206],
  ["Al-Anfal", "الأنفال", 75],
  ["At-Taubah", "التوبة", 129],
  ["Yunus", "يونس", 109],
  ["Hud", "هود", 123],
  ["Yusuf", "يوسف", 111],
  ["Ar-Ra'd", "الرعد", 43],
  ["Ibrahim", "إبراهيم", 52],
  ["Al-Hijr", "الحجر", 99],
  ["An-Nahl", "النحل", 128],
  ["Al-Isra'", "الإسراء", 111],
  ["Al-Kahf", "الكهف", 110],
  ["Maryam", "مريم", 98],
  ["Taha", "طه", 135],
  ["Al-Anbiya'", "الأنبياء", 112],
  ["Al-Hajj", "الحج", 78],
  ["Al-Mu'minun", "المؤمنون", 118],
  ["An-Nur", "النور", 64],
  ["Al-Furqan", "الفرقان", 77],
  ["Asy-Syu'ara'", "الشعراء", 227],
  ["An-Naml", "النمل", 93],
  ["Al-Qasas", "القصص", 88],
  ["Al-'Ankabut", "العنكبوت", 69],
  ["Ar-Rum", "الروم", 60],
  ["Luqman", "لقمان", 34],
  ["As-Sajdah", "السجدة", 30],
  ["Al-Ahzab", "الأحزاب", 73],
  ["Saba'", "سبأ", 54],
  ["Fatir", "فاطر", 45],
  ["Yasin", "يس", 83],
  ["As-Saffat", "الصافات", 182],
  ["Sad", "ص", 88],
  ["Az-Zumar", "الزمر", 75],
  ["Ghafir", "غافر", 85],
  ["Fussilat", "فصلت", 54],
  ["Asy-Syura", "الشورى", 53],
  ["Az-Zukhruf", "الزخرف", 89],
  ["Ad-Dukhan", "الدخان", 59],
  ["Al-Jasiyah", "الجاثية", 37],
  ["Al-Ahqaf", "الأحقاف", 35],
  ["Muhammad", "محمد", 38],
  ["Al-Fath", "الفتح", 29],
  ["Al-Hujurat", "الحجرات", 18],
  ["Qaf", "ق", 45],
  ["Az-Zariyat", "الذاريات", 60],
  ["At-Tur", "الطور", 49],
  ["An-Najm", "النجم", 62],
  ["Al-Qamar", "القمر", 55],
  ["Ar-Rahman", "الرحمن", 78],
  ["Al-Waqi'ah", "الواقعة", 96],
  ["Al-Hadid", "الحديد", 29],
  ["Al-Mujadilah", "المجادلة", 22],
  ["Al-Hasyr", "الحشر", 24],
  ["Al-Mumtahanah", "الممتحنة", 13],
  ["As-Saff", "الصف", 14],
  ["Al-Jumu'ah", "الجمعة", 11],
  ["Al-Munafiqun", "المنافقون", 11],
  ["At-Tagabun", "التغابن", 18],
  ["At-Talaq", "الطلاق", 12],
  ["At-Tahrim", "التحريم", 12],
  ["Al-Mulk", "الملك", 30],
  ["Al-Qalam", "القلم", 52],
  ["Al-Haqqah", "الحاقة", 52],
  ["Al-Ma'arij", "المعارج", 44],
  ["Nuh", "نوح", 28],
  ["Al-Jinn", "الجن", 28],
  ["Al-Muzzammil", "المزمل", 20],
  ["Al-Muddassir", "المدثر", 56],
  ["Al-Qiyamah", "القيامة", 40],
  ["Al-Insan", "الإنسان", 31],
  ["Al-Mursalat", "المرسلات", 50],
  ["An-Naba'", "النبأ", 40],
  ["An-Nazi'at", "النازعات", 46],
  ["'Abasa", "عبس", 42],
  ["At-Takwir", "التكوير", 29],
  ["Al-Infitar", "الانفطار", 19],
  ["Al-Mutaffifin", "المطففين", 36],
  ["Al-Insyiqaq", "الانشقاق", 25],
  ["Al-Buruj", "البروج", 22],
  ["At-Tariq", "الطارق", 17],
  ["Al-A'la", "الأعلى", 19],
  ["Al-Gasyiyah", "الغاشية", 26],
  ["Al-Fajr", "الفجر", 30],
  ["Al-Balad", "البلد", 20],
  ["Asy-Syams", "الشمس", 15],
  ["Al-Lail", "الليل", 21],
  ["Ad-Duha", "الضحى", 11],
  ["Al-Insyirah", "الشرح", 8],
  ["At-Tin", "التين", 8],
  ["Al-'Alaq", "العلق", 19],
  ["Al-Qadr", "القدر", 5],
  ["Al-Bayyinah", "البينة", 8],
  ["Az-Zalzalah", "الزلزلة", 8],
  ["Al-'Adiyat", "العاديات", 11],
  ["Al-Qari'ah", "القارعة", 11],
  ["At-Takasur", "التكاثر", 8],
  ["Al-'Asr", "العصر", 3],
  ["Al-Humazah", "الهمزة", 9],
  ["Al-Fil", "الفيل", 5],
  ["Quraisy", "قريش", 4],
  ["Al-Ma'un", "الماعون", 7],
  ["Al-Kausar", "الكوثر", 3],
  ["Al-Kafirun", "الكافرون", 6],
  ["An-Nasr", "النصر", 3],
  ["Al-Lahab", "اللهب", 5],
  ["Al-Ikhlas", "الإخلاص", 4],
  ["Al-Falaq", "الفلق", 5],
  ["An-Nas", "الناس", 6],
];

export type Surah = { number: number; name: string; arabic: string; verses: number };

/** The 114 surahs in their order. Where a juz starts is the server's to say (0061 BR-006). */
export const surahs: readonly Surah[] = table.map(([name, arabic, verses], index) => ({
  number: index + 1,
  name,
  arabic,
  verses,
}));

export const surahOf = (number: number): Surah | undefined => surahs[number - 1];

/** "Al-Baqarah 1–5", or "Al-Ikhlas 1 – An-Nas 6" over several surahs. */
export function passageText(first: Verse, last: Verse): string {
  const from = `${surahOf(first.surah)?.name ?? ""} ${formatNumber(first.ayah)}`;
  if (first.surah !== last.surah)
    return `${from} – ${surahOf(last.surah)?.name ?? ""} ${formatNumber(last.ayah)}`;
  return first.ayah === last.ayah ? from : `${from}–${formatNumber(last.ayah)}`;
}

/** The same in names only when the surahs are whole: "Al-A'la – An-Nas". */
export function spanText(first: Verse, last: Verse): string {
  if (first.ayah !== 1 || last.ayah !== surahOf(last.surah)?.verses)
    return passageText(first, last);
  const names = [...new Set([first.surah, last.surah])].map((number) => surahOf(number)?.name);
  return names.join(" – ");
}
