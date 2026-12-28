import type { ClassDiary, ClassDiaryForm, DiaryNote } from "@cendekia/api-client/preschool";

/** What was typed on top of the day as the server has it. */
export type Edits = { activity?: string; notes: Readonly<Record<string, DiaryNote>> };
export const noEdits: Edits = { notes: {} };

export const noteOf = ({ notes }: Pick<ClassDiary, "notes">, edits: Edits, child: string) =>
  edits.notes[child] ??
  notes.find(({ studentId }) => studentId === child) ?? { studentId: child, note: "" };

export const activityOf = ({ activity }: Pick<ClassDiary, "activity">, edits: Edits) =>
  edits.activity ?? activity;

const same = (a: DiaryNote, b: DiaryNote) =>
  a.note === b.note && a.meal === b.meal && a.mood === b.mood;

/** How many parts differ from what is saved. */
export function changeCount(diary: ClassDiary, edits: Edits) {
  const notes = Object.values(edits.notes).filter(
    (note) => !same(note, noteOf(diary, noEdits, note.studentId)),
  ).length;
  return notes + Number(activityOf(diary, edits) !== diary.activity);
}

/** The whole day as it is sent; a child without a word, a meal or a mood is left out. */
export const diaryForm = (diary: ClassDiary, edits: Edits, send: boolean): ClassDiaryForm => ({
  activity: activityOf(diary, edits),
  send,
  notes: diary.pupils
    .map(({ id }) => noteOf(diary, edits, id))
    .filter(({ note, meal, mood }) => note.trim() || meal || mood),
});
