import type { NumberSeries } from "@cendekia/api-client/setting";
import { m } from "@cendekia/i18n/messages";

/** The parts of a number that fill themselves in, as the server writes them and as people read them. */
const words = {
  "{YYYY}": "{tahun}",
  "{YY}": "{tahun:2}",
  "{MM}": "{bulan}",
  "{ROM}": "{romawi}",
} as const;
const codes: Partial<Record<string, string>> = Object.fromEntries(
  Object.entries(words).map(([code, word]) => [word, code]),
);

/** A format, or a server's sentence about one, with its parts in Indonesian. */
export const toWords = (text: string) =>
  text
    .replaceAll(/\{(?:YYYY|YY|MM|ROM)\}/g, (code) => words[code as keyof typeof words])
    .replaceAll("{SEQ:", "{urut:");

/** What a person typed as the server's format. Letters outside the parts are always capitals. */
export const toFormat = (text: string) =>
  text
    .trim()
    .split(/(\{[^{}]*\})/)
    .map((piece) => {
      if (!piece.startsWith("{")) return piece.toUpperCase();
      const word = piece.toLowerCase();
      return codes[word] ?? word.replace("{urut:", "{SEQ:");
    })
    .join("");

const romans = ["I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"];

/** The number a format gives on a day ("2027-01-11"); undefined while a part is unknown or unfinished. */
export function sampleNumber(format: string, sequence: number, day: string): string | undefined {
  const [year = "", month = ""] = day.split("-");
  const filled = format
    .replaceAll("{YYYY}", year)
    .replaceAll("{YY}", year.slice(-2))
    .replaceAll("{MM}", month)
    .replaceAll("{ROM}", romans[Number(month) - 1] ?? "")
    .replaceAll(/\{SEQ:([1-9])\}/g, (_, width: string) =>
      String(sequence).padStart(Number(width), "0"),
    );
  return format.includes("{SEQ:") && !/[{}]/.test(filled) ? filled : undefined;
}

export const resetText: Record<NumberSeries["resetPeriod"], () => string> = {
  yearly: m.settings_series_yearly,
  monthly: m.settings_series_monthly,
  never: m.settings_series_never,
};
