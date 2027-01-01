import type { DepartedPupil, Mark, Pupil } from "@cendekia/api-client/attendance";

import { choiceOf, type Choice } from "./marks";

/**
 * The pupils whose mark a request would change, with the mark now and the one proposed. A pupil who left the class has
 * a mark now and none proposed.
 */
export function differences(
  pupils: readonly Pupil[],
  now: readonly Mark[],
  proposed: readonly Mark[],
  departed: readonly DepartedPupil[] = [],
): { id: string; name: string; before?: Choice; after?: Choice }[] {
  const before = new Map(now.map((mark) => [mark.studentId, choiceOf(mark)]));
  const after = new Map(proposed.map((mark) => [mark.studentId, choiceOf(mark)]));
  const changed = pupils.flatMap(({ id, name }) => {
    const next = after.get(id);
    return next && next !== before.get(id)
      ? [{ id, name, before: before.get(id), after: next }]
      : [];
  });
  const names = new Map(departed.map(({ id, name }) => [id, name]));
  const gone = now.flatMap(({ studentId: id }) =>
    !after.has(id) ? [{ id, name: names.get(id) ?? "", before: before.get(id) }] : [],
  );
  return [...changed, ...gone];
}
