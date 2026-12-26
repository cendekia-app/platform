const ONES = [
  "",
  "satu",
  "dua",
  "tiga",
  "empat",
  "lima",
  "enam",
  "tujuh",
  "delapan",
  "sembilan",
  "sepuluh",
  "sebelas",
] as const;

const SCALES: readonly [number, string][] = [
  [1e12, "triliun"],
  [1e9, "miliar"],
  [1e6, "juta"],
  [1e3, "ribu"],
];

function words(n: number): string {
  if (n < 12) return ONES[n] ?? "";
  if (n < 20) return `${ONES[n - 10] ?? ""} belas`;
  if (n < 100) return `${ONES[Math.floor(n / 10)] ?? ""} puluh ${words(n % 10)}`;
  if (n < 200) return `seratus ${words(n - 100)}`;
  if (n < 1000) return `${ONES[Math.floor(n / 100)] ?? ""} ratus ${words(n % 100)}`;
  if (n < 2000) return `seribu ${words(n - 1000)}`;
  for (const [size, name] of SCALES) {
    if (n >= size) return `${words(Math.floor(n / size))} ${name} ${words(n % size)}`;
  }
  return "";
}

/**
 * A rupiah amount in Indonesian words, as a receipt writes it:
 * 1.250.000 -> "Satu juta dua ratus lima puluh ribu rupiah".
 * Whole rupiah only; money in Cendekia is never fractional.
 */
export function terbilang(amount: number): string {
  if (!Number.isFinite(amount)) return "Nol rupiah";
  const n = Math.trunc(Math.abs(amount));
  if (n === 0) return "Nol rupiah";
  const text = words(n).replace(/\s+/g, " ").trim();
  if (amount < 0) return `Minus ${text} rupiah`;
  return `${text.charAt(0).toUpperCase()}${text.slice(1)} rupiah`;
}
