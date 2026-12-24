import type { EntryKind } from "../model/school-calendar";

/** How each kind looks: a filled line in the wide month, a dot in the narrow one and in the list. */
export const kindLook: Record<EntryKind, { line: string; dot: string }> = {
  activity: { line: "bg-primary-soft text-primary-ink", dot: "bg-primary" },
  exam: { line: "bg-warning-soft text-warning-ink", dot: "bg-warning" },
  meeting: { line: "bg-success-soft text-success-ink", dot: "bg-success" },
  holiday: { line: "bg-destructive-soft text-destructive-ink", dot: "bg-destructive" },
  term: { line: "bg-subtle text-muted-foreground", dot: "bg-faint-foreground" },
};
