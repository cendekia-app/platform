import type {
  LibraryImport,
  LibraryImportSkip,
  NewLibraryBook,
} from "@cendekia/api-client/library";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { fromCsv } from "~/lib/spreadsheet";

type Part =
  | "title"
  | "authors"
  | "publisher"
  | "year"
  | "isbn"
  | "callNumber"
  | "subject"
  | "codes"
  | "count";

/** Column titles as SLiMS writes them (spec 0044) and as schools do, without spaces and marks. */
const names: Record<Part, readonly string[]> = {
  title: ["title", "judul", "judulbuku", "namabuku"],
  authors: ["authors", "author", "pengarang", "penulis"],
  publisher: ["publishername", "publisher", "penerbit"],
  year: ["publishyear", "year", "tahun", "tahunterbit"],
  isbn: ["isbnissn", "isbn"],
  callNumber: ["callnumber", "nomorpanggil", "nopanggil"],
  subject: ["topics", "subject", "subjek", "topik", "kategori"],
  codes: ["itemcode", "kode", "kodeeksemplar", "nomorinduk", "noinduk", "barcode"],
  count: ["copies", "jumlah", "eksemplar", "jumlaheksemplar"],
};
/** SLiMS leaves its header out when asked to. Its columns then stand in this order. */
const slims: Partial<Record<Part, number>> = {
  title: 0,
  isbn: 3,
  publisher: 4,
  year: 5,
  callNumber: 8,
  authors: 15,
  subject: 16,
  codes: 17,
};
const slimsWidth = 18;

/** The longest texts the library keeps. */
const longest = {
  title: 300,
  authors: 300,
  publisher: 150,
  isbn: 32,
  callNumber: 50,
  subject: 200,
};
const longestCode = 32;
const mostCopies = 100;

const plain = (cell: string) => cell.toLowerCase().replaceAll(/[^a-z]/g, "");

/** One line without control characters; SLiMS writes a line break as `\n`. */
const line = (cell: string) =>
  cell
    .replaceAll(/\\[nr]/g, " ")
    .replaceAll(/\s+/g, " ")
    .replaceAll(/\p{Cc}/gu, "")
    .trim();
/** The values in one cell. SLiMS writes several as `<A><B>`, schools put `marks` between them. */
const valuesOf = (cell: string, marks: RegExp) =>
  (/^<.*>$/s.test(cell) ? cell.slice(1, -1).split("><") : cell.split(marks))
    .map(line)
    .filter((value) => value && value !== "-");

function columnsOf(
  rows: string[][],
): { at: Partial<Record<Part, number>>; body: string[][] } | undefined {
  const [head = [], ...rest] = rows;
  const titles = head.map(plain);
  const at: Partial<Record<Part, number>> = {};
  for (const part of Object.keys(names) as Part[]) {
    const found = titles.findIndex((title) => names[part].includes(title));
    if (found >= 0) at[part] = found;
  }
  if (at.title !== undefined) return { at, body: rest };
  return head.length === slimsWidth ? { at: slims, body: rows } : undefined;
}

export type BooksFound = {
  rows: NewLibraryBook[];
  /** How many copies the rows bring. */
  copies: number;
  /** Lines without a title, counted from 1 under the header. */
  untitled: number[];
  /** Texts cut to the length the library keeps. */
  cut: number;
  /** Codes too long to be one. */
  dropped: number;
};

/** Titles in a SLiMS file or a copied table; undefined without a column for the title. */
export function readBooks(text: string): BooksFound | undefined {
  const table = columnsOf(fromCsv(text).filter((cells) => cells.some((cell) => cell.trim())));
  if (!table) return undefined;
  const found: BooksFound = { rows: [], copies: 0, untitled: [], cut: 0, dropped: 0 };
  for (const [index, cells] of table.body.entries()) {
    const cell = (part: Part) => cells[table.at[part] ?? -1] ?? "";
    const fit = (part: keyof typeof longest, value: string) => {
      if (value.length <= longest[part]) return value;
      found.cut += 1;
      return value.slice(0, longest[part]).trimEnd();
    };
    const title = fit("title", line(cell("title")));
    if (!title) {
      found.untitled.push(index + 1);
      continue;
    }
    const written = [...new Set(valuesOf(cell("codes"), /[;,\s]/))];
    const codes = written.filter((code) => code.length <= longestCode).slice(0, mostCopies);
    const count = Math.min(Number(/\d+/.exec(cell("count"))?.[0] ?? 0), mostCopies);
    const year = Number(/\b\d{4}\b/.exec(cell("year"))?.[0] ?? 0);
    found.dropped += written.length - codes.length;
    found.copies += codes.length || count;
    found.rows.push({
      title,
      // A comma belongs to a name, as in "Hirata, Andrea".
      authors: fit("authors", valuesOf(cell("authors"), /[;\n]/).join("; ")),
      publisher: fit("publisher", line(cell("publisher"))),
      isbn: fit("isbn", line(cell("isbn"))),
      callNumber: fit("callNumber", line(cell("callNumber"))),
      subject: fit("subject", valuesOf(cell("subject"), /[;,\n]/).join(", ")),
      lendable: true,
      ...(year > 0 && year <= 2100 ? { year } : {}),
      copies: codes.length ? { codes } : count ? { count } : {},
    });
  }
  return found;
}

/** In words, what a table lost on the way in; undefined when nothing. */
export function lossText({ untitled, cut, dropped }: BooksFound) {
  const shown = untitled.slice(0, 5).join(", ");
  const more = untitled.length > 5 ? ` (+${formatNumber(untitled.length - 5)})` : "";
  const texts = [
    untitled.length > 0 && m.lib_import_untitled({ lines: shown + more }),
    cut > 0 && m.lib_import_cut({ count: formatNumber(cut) }),
    dropped > 0 && m.lib_import_dropped({ count: formatNumber(dropped) }),
  ].filter((text) => text !== false);
  return texts.length ? texts.join(". ") : undefined;
}

/** Copies or titles the library left out, by the name of the book. */
export type LeftOut = { title: string; code?: string; reason: LibraryImportSkip["reason"] };
export type ImportOutcome = { books: number; copies: number; leftOut: LeftOut[] };

const perRequest = 500;

/**
 * Sends the rows in parts and says after each how many are in. A second try finds what is there already, so a dropped
 * connection costs nothing.
 */
export async function sendBooks(
  rows: readonly NewLibraryBook[],
  send: (part: NewLibraryBook[]) => Promise<LibraryImport>,
  progress: (done: number) => void,
): Promise<ImportOutcome> {
  const outcome: ImportOutcome = { books: 0, copies: 0, leftOut: [] };
  async function next(from: number): Promise<ImportOutcome> {
    const part = rows.slice(from, from + perRequest);
    if (!part.length) return outcome;
    const { books, copies, skipped } = await send(part);
    outcome.books += books;
    outcome.copies += copies;
    for (const { row, code, reason } of skipped)
      outcome.leftOut.push({ title: part[row]?.title ?? "", reason, ...(code ? { code } : {}) });
    progress(from + part.length);
    return next(from + perRequest);
  }
  return next(0);
}
