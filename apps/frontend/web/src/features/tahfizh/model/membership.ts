import type { Halaqah } from "@cendekia/api-client/tahfizh";

/** The circle a pupil would leave. */
export const circleOf = (circles: readonly Halaqah[], pupil: string) =>
  circles.find(({ pupils }) => pupils.some(({ id }) => id === pupil));

/** The new choice within one class, with what was picked in the other classes kept. */
export const pickWithin = (
  all: readonly string[],
  shown: readonly string[],
  picked: readonly string[],
) => [...all.filter((id) => !shown.includes(id)), ...picked.filter((id) => shown.includes(id))];
