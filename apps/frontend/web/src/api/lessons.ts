/** One subject somebody teaches in one class this year. */
export type Lesson = {
  id: string;
  staffId: string;
  subjectId: string;
  subjectName: string;
  grade: string;
  className: string;
};

/** Where a question, an exam or a lesson plan belongs. */
export type Place = { subjectId: string; grade: string };

/** The subjects a teacher has, each with its levels. */
export function placesOf(lessons: readonly Lesson[]) {
  const subjects = new Map(lessons.map(({ subjectId, subjectName }) => [subjectId, subjectName]));
  return {
    subjects: [...subjects].map(([value, label]) => ({ value, label })),
    gradesOf: (subjectId: string) => [
      ...new Set(lessons.filter((l) => l.subjectId === subjectId).map(({ grade }) => grade)),
    ],
  };
}

/** The subject and level a new record starts with. */
export function firstPlace(lessons: readonly Lesson[]): Place {
  const [first] = lessons;
  return { subjectId: first?.subjectId ?? "", grade: first?.grade ?? "" };
}
