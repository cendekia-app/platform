import type { Halaqahs } from "@cendekia/api-client/tahfizh";

/** Whom a teacher looks at together: a circle, or the class they lead. */
export type Group = { kind: "halaqah" | "class"; id: string; name: string };

/** Circles first, because that is where deposits are heard; closed ones are left out. */
export const groupsOf = ({ halaqahs, classes }: Halaqahs): Group[] => [
  ...halaqahs
    .filter(({ archived }) => !archived)
    .map(({ id, name }): Group => ({ kind: "halaqah", id, name })),
  ...classes.map(({ id, name }): Group => ({ kind: "class", id, name })),
];
