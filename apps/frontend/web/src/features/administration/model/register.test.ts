import type { CardContent } from "@cendekia/api-client/grading";
import { expect, it } from "vitest";

import { registerMarks } from "./register";

const card = (
  schoolYear: string,
  semester: number,
  scores: Record<string, number | undefined>,
) => ({
  content: {
    schoolYear,
    semester,
    className: "6A",
    subjects: Object.entries(scores).map(([name, score]) => ({
      name,
      ...(score === undefined ? {} : { score }),
    })),
  } as unknown as CardContent,
});

it("puts report cards side by side from the first semester on", () => {
  const { terms, rows } = registerMarks([
    card("2026/2027", 1, { Matematika: 88, IPAS: 80 }),
    card("2025/2026", 2, { Matematika: 85, Mulok: undefined }),
    card("2025/2026", 1, { Matematika: 80 }),
  ]);
  expect(terms.map(({ schoolYear, semester }) => `${schoolYear} ${semester}`)).toEqual([
    "2025/2026 1",
    "2025/2026 2",
    "2026/2027 1",
  ]);
  expect(rows).toEqual([
    { subject: "Matematika", scores: [80, 85, 88] },
    { subject: "IPAS", scores: [undefined, undefined, 80] },
  ]);
});
