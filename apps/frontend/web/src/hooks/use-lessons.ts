import {
  listSubjects,
  listTeaching,
  type Subjects,
  type TeachingList,
} from "@cendekia/api-client/academic";
import { useQuery } from "@tanstack/react-query";

import { json, ok } from "~/api/desk-requests";
import type { Lesson } from "~/api/lessons";
import { readSchoolYears } from "~/api/school-years";
import { useMyStaffId } from "~/hooks/use-my-staff-id";

async function readLessons(unit: string): Promise<Lesson[]> {
  const year = (await readSchoolYears(unit)).find(({ status }) => status === "active");
  if (!year) return [];
  const { items } = await ok<TeachingList>(listTeaching({ schoolYearId: year.id }, json(unit)));
  return items.flatMap(({ classGroupName, gradeLevelName, items: rows }) =>
    rows.map(({ id, staffId, subjectId, subjectName }) => ({
      id,
      staffId,
      subjectId,
      subjectName,
      grade: gradeLevelName,
      className: classGroupName,
    })),
  );
}

/** The subjects of the school, and what the signed-in person teaches this year. */
export function useLessons(unit: string) {
  const { staffId } = useMyStaffId(unit);
  const lessons = useQuery({
    queryKey: ["academic", unit, "lessons"],
    queryFn: () => readLessons(unit),
    staleTime: 5 * 60_000,
  });
  const subjects = useQuery({
    queryKey: ["academic", unit, "subjects"],
    queryFn: async () => (await ok<Subjects>(listSubjects(json(unit)))).items,
    staleTime: 5 * 60_000,
  });
  return {
    all: lessons.data ?? [],
    mine: (lessons.data ?? []).filter((lesson) => lesson.staffId === staffId),
    subjects: subjects.data ?? [],
    subjectName: (id: string) => subjects.data?.find((subject) => subject.id === id)?.name ?? "",
  };
}

export type Lessons = ReturnType<typeof useLessons>;
