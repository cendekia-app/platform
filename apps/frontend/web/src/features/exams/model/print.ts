import type { ExamItem } from "@cendekia/api-client/exam";

/** The questions a passage belongs to, given at the first of them; nothing for the others. */
export function passageSpan(items: readonly ExamItem[], index: number) {
  const passageAt = (i: number) => items[i]?.question.passage;
  const passage = passageAt(index);
  if (!passage || passageAt(index - 1) === passage) return undefined;
  let last = index;
  while (passageAt(last + 1) === passage) last += 1;
  return { from: index + 1, to: last + 1 };
}
