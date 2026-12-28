/** What a button puts into a text: `hold` stands in between until the teacher types over it. */
export type Insert = {
  before: string;
  hold: () => string;
  after: string;
  /** Belongs inside \( \). */
  formula?: boolean;
  /** Starts on a line of its own. */
  line?: boolean;
};

const openings = (text: string, sign: string) => text.split(sign).length;

/** The text with something put around or in place of the selection, and what is selected afterwards. */
export function insert(text: string, from: number, to: number, what: Insert) {
  const ahead = text.slice(0, from);
  const inFormula = openings(ahead, "\\(") > openings(ahead, "\\)");
  const wrap = what.formula && !inFormula;
  const lead = what.line && ahead && !ahead.endsWith("\n") ? "\n" : "";
  const held = (!what.line && text.slice(from, to)) || what.hold();
  const before = lead + (wrap ? "\\(" : "") + what.before;
  const put = before + held + what.after + (wrap ? "\\)" : "");
  const start = from + before.length;
  return {
    from,
    to,
    put,
    text: ahead + put + text.slice(to),
    select: [start, start + held.length] as const,
  };
}
