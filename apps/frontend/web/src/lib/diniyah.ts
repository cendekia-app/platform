import type { CardContent, CardSubject, ReportEntry } from "@cendekia/api-client/grading";
import { m } from "@cendekia/i18n/messages";

/** The report book of a madrasah diniyah takmiliyah (spec 0062): what its letters mean and which words it asks for. */

type Manner = "conduct" | "diligence" | "cleanliness";
export type Mark = NonNullable<ReportEntry["conduct"]>;
export type Manners = Pick<ReportEntry, Manner>;

export const manners: readonly { key: Manner; label: () => string }[] = [
  { key: "conduct", label: m.mdt_conduct },
  { key: "diligence", label: m.mdt_diligence },
  { key: "cleanliness", label: m.mdt_cleanliness },
];

export const markWords: Record<Mark, () => string> = {
  A: m.mdt_mark_a,
  B: m.mdt_mark_b,
  C: m.mdt_mark_c,
  K: m.mdt_mark_k,
};

export const mannersGiven = (entry: Manners) => manners.every(({ key }) => entry[key]);

/** Conduct, diligence and cleanliness in words; nothing for another kind of school. */
export const mannerRows = (content: Pick<CardContent, Manner>): [string, string][] =>
  manners.flatMap(({ key, label }): [string, string][] => {
    const mark = content[key];
    return mark ? [[label(), `${mark} (${markWords[mark]()})`]] : [];
  });

/** "Huruf B, rata-rata kelas 78": how a score stands in the report book, empty outside it. */
export const standing = ({ letter, classAverage }: Pick<CardSubject, "letter" | "classAverage">) =>
  [
    letter && m.mdt_letter_of({ letter }),
    classAverage !== undefined && m.mdt_average_of({ score: classAverage }),
  ]
    .filter(Boolean)
    .join(", ");
