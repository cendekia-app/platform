const cellsOf = (line: string) => {
  const by = line.includes("\t") ? "\t" : line.includes(";") ? ";" : ",";
  return line.split(by).map((cell) => cell.trim().replace(/^"(.*)"$/, "$1"));
};
const isNis = (cell: string) => /^nis$/i.test(cell);

export type PastedTable = {
  header: string[];
  /** Rows under the header, each with the pupil's NIS taken out in front. */
  rows: { nis: string; cells: string[] }[];
};

/** A table of pupils copied from a spreadsheet or read from a CSV file; undefined without a header that has NIS. */
export function readPupilTable(text: string): PastedTable | undefined {
  const lines = text
    .replaceAll("\r", "")
    .replace(/^\uFEFF/, "")
    .split("\n")
    .filter((line) => line.trim())
    .map(cellsOf);
  const head = lines.findIndex((cells) => cells.some(isNis));
  const header = lines[head];
  if (!header) return undefined;
  const nis = header.findIndex(isNis);
  return { header, rows: lines.slice(head + 1).map((cells) => ({ nis: cells[nis] ?? "", cells })) };
}
