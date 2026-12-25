import type {
  CourseMark,
  CourseMarkStatus,
  CourseProgramme,
  CourseProgrammeForm,
  CourseScoreForm,
  CourseSessionPage,
} from "@cendekia/api-client/course";

import { formText } from "~/lib/form-text";

export const mostMaterials = 30;

/** A material on the form; `id` ties it to the scores it already has. */
export type MaterialRow = { key: string; id?: string; name: string };

export const newMaterial = (): MaterialRow => ({ key: crypto.randomUUID(), name: "" });

export const materialRows = (programme?: CourseProgramme): MaterialRow[] =>
  programme?.materials.map(({ id, name }) => ({ key: id, id, name })) ?? [newMaterial()];

export const materialsOf = (rows: readonly MaterialRow[]): CourseProgrammeForm["materials"] =>
  rows.flatMap(({ id, name }) => {
    const text = name.trim();
    return text ? [{ ...(id && { id }), name: text }] : [];
  });

export const wholeNumber = (form: FormData, name: string) => Number(formText(form, name));

/** One line per material; an empty field takes the score away. */
export const scoresOf = (
  form: FormData,
  materials: CourseProgramme["materials"],
): CourseScoreForm[] =>
  materials.map(({ id }) => {
    const text = formText(form, id);
    return text ? { materialId: id, score: Number(text) } : { materialId: id };
  });

export type Marks = Readonly<Record<string, CourseMarkStatus | undefined>>;

export const marksOf = ({ learners }: CourseSessionPage): Marks =>
  Object.fromEntries(learners.map(({ learnerId, status }) => [learnerId, status]));

/** Whoever has no mark yet came; an exception someone already marked stays. */
export const restPresent = ({ learners }: CourseSessionPage, marks: Marks): Marks =>
  Object.fromEntries(learners.map(({ learnerId }) => [learnerId, marks[learnerId] ?? "present"]));

/** Everybody's mark, or undefined while somebody has none. */
export function completeMarks(
  { learners }: CourseSessionPage,
  marks: Marks,
): CourseMark[] | undefined {
  const items = learners.flatMap(({ learnerId }) => {
    const status = marks[learnerId];
    return status ? [{ learnerId, status }] : [];
  });
  return items.length === learners.length ? items : undefined;
}
