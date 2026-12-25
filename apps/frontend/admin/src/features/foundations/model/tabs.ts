/** The parts of a foundation's page, in the order they are read. */
export const foundationTabs = [
  "summary",
  "schools",
  "licence",
  "credits",
  "board",
  "support",
] as const;
export type FoundationTab = (typeof foundationTabs)[number];
