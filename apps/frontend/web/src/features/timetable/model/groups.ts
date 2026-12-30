import type { DivisionForm, PupilGroups } from "@cendekia/api-client/academic";

/** A group as its form holds it. `key` tells new groups apart until the school gives them an ID. */
export type GroupDraft = {
  key: string;
  id?: string;
  name: string;
  teachingId: string;
  staffId: string;
};
export type DivisionDraft = {
  id?: string;
  name: string;
  groups: GroupDraft[];
  /** The group key of each pupil; a pupil without one is absent. */
  of: Readonly<Record<string, string>>;
};

export function draftOf(division: PupilGroups["divisions"][number]): DivisionDraft {
  return {
    id: division.id,
    name: division.name,
    groups: division.groups.map(({ id, name, teachingId, staffId }) => ({
      key: id,
      id,
      name,
      teachingId,
      staffId,
    })),
    of: Object.fromEntries(
      division.groups.flatMap((group) => group.studentIds.map((pupil) => [pupil, group.id])),
    ),
  };
}

const formOf = ({ id, name, groups, of }: DivisionDraft): DivisionForm => ({
  ...(id ? { id } : {}),
  name: name.trim(),
  groups: groups.map((group) => ({
    ...(group.id ? { id: group.id } : {}),
    name: group.name.trim(),
    teachingId: group.teachingId,
    staffId: group.staffId,
    studentIds: Object.keys(of).filter((pupil) => of[pupil] === group.key),
  })),
});

/** Every division of the class with one of them written, added or, with no draft, taken away. */
export function divisionsWith(
  read: PupilGroups,
  id: string | undefined,
  draft: DivisionDraft | undefined,
): DivisionForm[] {
  const all = read.divisions.map((division) =>
    division.id === id ? draft && formOf(draft) : formOf(draftOf(division)),
  );
  if (!id && draft) all.push(formOf(draft));
  return all.filter((division) => division !== undefined);
}
