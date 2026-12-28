import { readFormula, type Formula } from "./formula";

/** Words in one script, with the language a screen reader and the fonts go by. Latin words have none. */
export type Piece =
  | { is: "words"; text: string; lang?: string }
  | { is: "bold" | "italic" | "underline"; pieces: Piece[] }
  | { is: "formula"; formula: Formula };

export type Block =
  | { is: "line"; text: string; rtl: boolean; lang?: string }
  | { is: "table"; rows: string[][] };

// Japanese mixes three scripts, so it comes before Chinese; the others each have one of their own.
const scripts = [
  { lang: "ar", signs: /\p{Script=Arabic}/u, rtl: true },
  { lang: "he", signs: /\p{Script=Hebrew}/u, rtl: true },
  { lang: "jv", signs: /\p{Script=Javanese}/u },
  { lang: "su", signs: /\p{Script=Sundanese}/u },
  { lang: "ban", signs: /\p{Script=Balinese}/u },
  { lang: "bug", signs: /\p{Script=Buginese}/u },
  { lang: "ko", signs: /\p{Script=Hangul}/u },
  { lang: "ja", signs: /[\p{Script=Hiragana}\p{Script=Katakana}]/u },
  { lang: "zh", signs: /\p{Script=Han}/u },
];

/** The words of a text by script. Spaces and signs between two words of one script stay with them. */
const runs =
  /(?:[\p{Script=Arabic}]|[\p{Script=Hebrew}]|[\p{Script=Javanese}]|[\p{Script=Sundanese}]|[\p{Script=Balinese}]|[\p{Script=Buginese}]|[\p{Script=Hangul}]|[\p{Script=Hiragana}\p{Script=Katakana}\p{Script=Han}])(?:[^\p{Script=Latin}\p{Decimal_Number}()[\]{}]*[\p{Script=Arabic}\p{Script=Hebrew}\p{Script=Javanese}\p{Script=Sundanese}\p{Script=Balinese}\p{Script=Buginese}\p{Script=Hangul}\p{Script=Hiragana}\p{Script=Katakana}\p{Script=Han}\p{M}])?[؟۔،。、！？]?/gu;

const scriptOf = (text: string) => scripts.find(({ signs }) => signs.test(text));

function words(text: string): Piece[] {
  const out: Piece[] = [];
  let from = 0;
  for (const { 0: run, index } of text.matchAll(runs)) {
    if (index > from) out.push({ is: "words", text: text.slice(from, index) });
    const lang = scriptOf(run)?.lang;
    out.push({ is: "words", text: run, ...(lang && { lang }) });
    from = index + run.length;
  }
  if (from < text.length) out.push({ is: "words", text: text.slice(from) });
  return out;
}

/**
 * Marks stand against a word on the inside and never inside one on the outside, so "2**3", "a_b" and the dots of
 * "____ dan ____" stay what they are.
 */
const marked =
  /\\\((.+?)\\\)|(?<![\p{L}\p{N}*])\*\*(?=[^\s*])(.+?)(?<=[^\s*])\*\*(?![\p{L}\p{N}*])|(?<![\p{L}\p{N}_])__(?=[^\s_])(.+?)(?<=[^\s_])__(?![\p{L}\p{N}_])|(?<![\p{L}\p{N}_])_(?=[^\s_])([^_]+?)(?<=[^\s_])_(?![\p{L}\p{N}_])/gu;

export function readPieces(text: string): Piece[] {
  const out: Piece[] = [];
  let from = 0;
  for (const found of text.matchAll(marked)) {
    const [all, source, bold, underline, italic] = found;
    const inside = bold ?? underline ?? italic;
    const formula = source === undefined ? undefined : readFormula(source);
    if (source !== undefined && !formula) continue; // shown as it was typed
    out.push(...words(text.slice(from, found.index)));
    if (formula) out.push({ is: "formula", formula });
    else
      out.push({
        is: bold === undefined ? (underline === undefined ? "italic" : "underline") : "bold",
        pieces: readPieces(inside ?? ""),
      });
    from = found.index + all.length;
  }
  out.push(...words(text.slice(from)));
  return out;
}

const cellsOf = (line: string) => line.split("\t").map((cell) => cell.trim());

/** The lines of a text. Two or more lines after each other with as many tabs, as a spreadsheet copies them, are a table. */
export function readBlocks(text: string): Block[] {
  const lines = text.split("\n");
  const out: Block[] = [];
  for (let i = 0; i < lines.length;) {
    const line = lines[i] ?? "";
    const width = cellsOf(line).length;
    const other = lines.findIndex((next, at) => at > i && cellsOf(next).length !== width);
    const end = other < 0 ? lines.length : other;
    if (width > 1 && end - i > 1) {
      out.push({ is: "table", rows: lines.slice(i, end).map(cellsOf) });
      i = end;
      continue;
    }
    // A line goes the way of its first letter, as a browser does it.
    const first = /\p{L}/u.exec(line.replaceAll(/\\\(.*?\\\)/gu, ""))?.[0] ?? "";
    const script = scriptOf(first);
    out.push({
      is: "line",
      text: line,
      rtl: script?.rtl ?? false,
      ...(script && { lang: script.lang }),
    });
    i++;
  }
  return out;
}

/** Whether a text shows as more than the letters that were typed. */
export const isRich = (text: string) =>
  readBlocks(text).some((block) => {
    if (block.is === "table" || block.lang) return true;
    return readPieces(block.text).some((piece) => piece.is !== "words" || piece.lang);
  });

/** One line without marks, for a list. */
export const plainWords = (text: string) => {
  const flat = (pieces: Piece[]): string =>
    pieces
      .map((piece) =>
        piece.is === "words"
          ? piece.text
          : piece.is === "formula"
            ? plainFormula(piece.formula)
            : flat(piece.pieces),
      )
      .join("");
  return flat(readPieces(text.replaceAll(/\s+/gu, " ")));
};

function plainFormula(formula: Formula): string {
  switch (formula.is) {
    case "row":
      return formula.parts.map(plainFormula).join(" ");
    case "fraction":
      return `${plainFormula(formula.top)}/${plainFormula(formula.bottom)}`;
    case "root":
      return `√${plainFormula(formula.of)}`;
    case "raised":
      return [
        plainFormula(formula.base),
        formula.down && `_${plainFormula(formula.down)}`,
        formula.up && `^${plainFormula(formula.up)}`,
      ]
        .filter(Boolean)
        .join("");
    case "topped":
      return plainFormula(formula.base);
    default:
      return formula.text;
  }
}
