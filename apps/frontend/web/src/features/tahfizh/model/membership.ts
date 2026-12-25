import type { Halaqah } from "@cendekia/api-client/tahfizh";

/** The circle a pupil would leave. */
export const circleOf = (circles: readonly Halaqah[], pupil: string) =>
  circles.find(({ pupils }) => pupils.some(({ id }) => id === pupil));
