import type { Mark, Pupil } from "@cendekia/api-client/attendance";

import { choiceOf, type Choice } from "./marks";

/** The pupils whose mark a request would change, with the mark now and the one proposed. */
export function differences(
  pupils: readonly Pupil[],
  now: readonly Mark[],
  proposed: readonly Mark[],
): { id: string; name: string; before?: Choice; after: Choice }[] {
  const before = new Map(now.map((mark) => [mark.studentId, choiceOf(mark)]));
  const after = new Map(proposed.map((mark) => [mark.studentId, choiceOf(mark)]));
  return pupils.flatMap(({ id, name }) => {
    const next = after.get(id);
    return next && next !== before.get(id)
      ? [{ id, name, before: before.get(id), after: next }]
      : [];
  });
}
