type ImportError = { row: number; column: string; problem: string };
export type ImportPreview = {
  added: number;
  updated: number;
  failed: number;
  errors: ImportError[];
};

const PROBLEMS: Omit<ImportError, "row">[] = [
  { column: "NISN", problem: "Harus 10 digit angka" },
  { column: "Tanggal lahir", problem: "Format tanggal tidak dikenali" },
  { column: "Rombel", problem: "Rombel tidak ada di tahun ajaran ini" },
  { column: "Nomor HP", problem: "Diawali 08 atau +62" },
];

/**
 * Deterministic dry-run preview for demo imports: the same file always gives the same breakdown,
 * so re-checking a file produces identical counts and error rows.
 */
export function previewImport(name: string, size: number, columns: number): ImportPreview {
  let h = Math.max(0, Math.trunc(size));
  for (const c of name) h = (h * 31 + c.charCodeAt(0)) >>> 0;
  const rows = 40 + (h % 160);
  const failed = h % 5;
  const updated = Math.floor((rows - failed) * (0.2 + ((h >>> 3) % 40) / 100));
  const added = rows - failed - updated;
  const seen = new Set<number>();
  const errors = Array.from({ length: failed }, (_, i) => {
    let row = 2 + ((h >> (i + 2)) % rows);
    while (seen.has(row)) row += 1;
    seen.add(row);
    const template = PROBLEMS[(i + Math.max(0, columns)) % PROBLEMS.length]!;
    return { row, ...template };
  }).toSorted((a, b) => a.row - b.row);
  return { added, updated, failed, errors };
}
