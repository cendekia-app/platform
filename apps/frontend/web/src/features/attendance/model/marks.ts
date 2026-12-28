import type { Mark, Pupil } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";

/** In the order a tap goes round. "Telat" is present and late, so an absence can never be late. */
export const choices = ["hadir", "sakit", "izin", "alpa", "telat"] as const;
export type Choice = (typeof choices)[number];
/** The marks a person has set so far, by pupil; a pupil without one is still open. */
export type Draft = Readonly<Record<string, Choice>>;

export const choiceLabel: Record<Choice, () => string> = {
  hadir: m.presence_hadir,
  telat: m.presence_telat,
  sakit: m.presence_sakit,
  izin: m.presence_izin,
  alpa: m.presence_unexcused,
};

/** The one letter on a pupil's button, and the key that sets it. */
export const letters: Record<Choice, string> = {
  hadir: "H",
  sakit: "S",
  izin: "I",
  alpa: "A",
  telat: "T",
};
export const choiceByLetter = (key: string) =>
  choices.find((choice) => letters[choice] === key.toUpperCase());

/** What the next tap gives. A pupil without a mark starts at present. */
export const nextChoice = (choice: Choice | undefined): Choice =>
  choices[choice ? (choices.indexOf(choice) + 1) % choices.length : 0]!;

export const choiceOf = (mark: Pick<Mark, "status" | "late">): Choice =>
  mark.status === "hadir" && mark.late ? "telat" : mark.status;

export const draftOf = (marks: readonly Mark[]): Draft =>
  Object.fromEntries(marks.map((mark) => [mark.studentId, choiceOf(mark)]));

/** Arrivals lead when a guardian has also reported an absence. It fills the form of a class nobody has sent yet; a teacher's own mark wins. */
export const proposedBy = (pupils: readonly Pupil[]): Draft =>
  Object.fromEntries(
    pupils.flatMap<[string, Choice]>(({ id, leave, arrival }) => {
      if (arrival) return [[id, arrival.late ? "telat" : "hadir"]];
      return leave ? [[id, leave.kind]] : [];
    }),
  );

/** Every pupil of the class with their mark, or null while someone is still open. */
export function marksOf(pupils: readonly Pupil[], draft: Draft): Mark[] | null {
  const marks: Mark[] = [];
  for (const { id } of pupils) {
    const choice = draft[id];
    if (!choice) return null;
    marks.push({
      studentId: id,
      status: choice === "telat" ? "hadir" : choice,
      late: choice === "telat",
    });
  }
  return marks;
}

export const openPupils = (pupils: readonly Pupil[], draft: Draft) =>
  pupils.filter(({ id }) => !draft[id]);

/** A class not sent yet starts present, except for the pupils in `draft`. */
export const fillPresent = (pupils: readonly Pupil[], draft: Draft): Draft => ({
  ...Object.fromEntries(pupils.map(({ id }) => [id, "hadir" as const])),
  ...draft,
});

/** Who was away first, then who came late, so a sent class answers "who is missing" at the top. */
const urgency: Record<Choice, number> = { alpa: 0, sakit: 1, izin: 2, telat: 3, hadir: 4 };
export const exceptionsFirst = (pupils: readonly Pupil[], draft: Draft) =>
  pupils.toSorted((a, b) => urgency[draft[a.id] ?? "hadir"] - urgency[draft[b.id] ?? "hadir"]);

/** How many pupils of the class hold each mark. */
export function tally(pupils: readonly Pupil[], draft: Draft): Record<Choice, number> {
  const counts = { hadir: 0, telat: 0, sakit: 0, izin: 0, alpa: 0 };
  for (const { id } of pupils) {
    const choice = draft[id];
    if (choice) counts[choice] += 1;
  }
  return counts;
}

/** True when a pupil's mark differs from the accepted one, so leaving would lose it. */
export const isChanged = (pupils: readonly Pupil[], draft: Draft, accepted: Draft) =>
  pupils.some(({ id }) => draft[id] !== undefined && draft[id] !== accepted[id]);
