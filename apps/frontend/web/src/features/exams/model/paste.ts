import type { ExamOption } from "@cendekia/api-client/exam";

import type { Content } from "./question";

/** One question as it was understood from pasted text, with its number in that text. */
export type Pasted = Content & { number: number };

const start = /^\s*(\d{1,3})\s*[.)]\s+(.*)$/;
const option = /^\s*([A-Fa-f])\s*[.)]\s*(.+)$/;
const label = /^\s*(kunci(?: jawaban)?|jawaban|pembahasan|indikator)\s*:\s*(.*)$/i;
/** Short options often share a line: "A. 2    B. 4    C. 6". */
const sameLine = /(?:\t+|\s{2,})(?=[A-Fa-f]\s*[.)]\s*\S)/;

const arabicLetters = ["أ", "ب", "ج", "د", "ه", "و"];
const arabicOption = /(^|\t|\s{2,})\s*(أ|ا|ب|ج|د|هـ?|و)\s*[.)](?=\s*\S)/g;
const latinLetter = (sign: string) =>
  "ABCDEF".charAt(arabicLetters.indexOf(sign === "ا" ? "أ" : sign.charAt(0)));

/** Numbers and letters of an Arabic exam (١. and أ.) in the form the rest reads; its words stay as they are. */
const withLatinNumbers = (line: string) =>
  line
    .replace(/^\s*[٠-٩]{1,3}(?=\s*[.)])/, (digits) =>
      digits.trim().replace(/./g, (digit) => String(digit.charCodeAt(0) - 0x0660)),
    )
    .replace(arabicOption, (_, gap: string, sign: string) => `${gap}${latinLetter(sign)}.`)
    .replace(
      /^(\s*(?:kunci(?: jawaban)?|jawaban)\s*:\s*)(أ|ا|ب|ج|د|هـ?|و)\s*$/i,
      (_, name: string, sign: string) => name + latinLetter(sign),
    );

type Part = "text" | "option" | "key" | "guide" | "indicator";
type Reading = {
  number: number;
  text: string[];
  options: string[];
  key: string[];
  guide: string[];
  indicator: string[];
  part: Part;
};

const read = (number: number, text: string): Reading => ({
  number,
  text: [text],
  options: [],
  key: [],
  guide: [],
  indicator: [],
  part: "text",
});

const partOf = (word: string): Part => {
  const name = word.toLowerCase();
  if (name === "pembahasan") return "guide";
  return name === "indikator" ? "indicator" : "key";
};

/**
 * Reads questions the way teachers write them: "1. …", "A. …", "Kunci: B", "Pembahasan: …". A line starts a new
 * question only when its number follows the last one, so a numbered list inside a question stays part of it.
 */
export function readQuestions(pasted: string): Pasted[] {
  const found: Reading[] = [];
  for (const raw of pasted.replaceAll("\r", "").replaceAll("\u00A0", " ").split("\n")) {
    const line = withLatinNumbers(raw);
    const last = found.at(-1);
    const next = start.exec(line);
    if (next && (!last || Number(next[1]) === last.number + 1)) {
      const text = next[2] ?? "";
      const [first = "", ...options] = text.split(sameLine);
      const follow = /^a/i.test(options[0] ?? "");
      const reading = read(Number(next[1]), follow ? first : text);
      found.push(reading);
      if (follow) addOptions(reading, options);
    } else if (last) addLine(last, line);
  }
  return found.map(toQuestion);
}

function addLine(to: Reading, line: string) {
  const named = label.exec(line);
  if (named) {
    to.part = partOf(named[1] ?? "");
    to[to.part as "key"].push(named[2] ?? "");
    return;
  }
  const parts = line.split(sameLine);
  const letter = option.exec(parts[0] ?? "")?.[1]?.toUpperCase();
  // The letters run on from A, so a sentence such as "C. Kolombus berlayar" inside a text is not taken for an option.
  if (letter === "ABCDEF".charAt(to.options.length) && to.part !== "guide") {
    addOptions(to, parts);
    return;
  }
  if (to.part === "option") to.options.push(`${to.options.pop() ?? ""}\n${line.trim()}`);
  else to[to.part].push(line.trim());
}

function addOptions(to: Reading, parts: string[]) {
  to.part = "option";
  for (const part of parts) to.options.push(option.exec(part)?.[2] ?? part);
}

const joined = (lines: string[]) => lines.join("\n").trim();

function toQuestion({ number, text, options, key, guide, indicator }: Reading): Pasted {
  const answer = joined(key);
  const about = {
    number,
    passage: "",
    text: joined(text),
    indicator: joined(indicator).replaceAll("\n", " "),
  };
  if (!options.length)
    return {
      ...about,
      kind: answer ? "short" : "essay",
      options: [],
      guide: [answer, joined(guide)].filter(Boolean).join("\n"),
    };
  const right = lettersOf(answer);
  return {
    ...about,
    kind: right.size > 1 ? "multiple" : "choice",
    options: options.map((value, i): ExamOption => ({
      text: value.trim(),
      correct: right.has("ABCDEF".charAt(i)),
    })),
    guide: joined(guide),
  };
}

/** "B", "b.", "AC", "A, C" and "A dan C" name letters; "B. Bandung" names B alone. */
function lettersOf(key: string): Set<string> {
  const list = /^\(?([A-F]{2,6}|[A-F](?:\s*(?:,|;|&|\bDAN\b|\s)\s*[A-F]\b)*)(?![A-Z])/.exec(
    key.toUpperCase(),
  );
  return new Set(list?.[1]?.replaceAll("DAN", "").match(/[A-F]/g) ?? []);
}
