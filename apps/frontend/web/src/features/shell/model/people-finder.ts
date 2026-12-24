export type PersonKind = "student" | "guardian" | "staff";
type FoundPerson = { id: string; name: string; note?: string };

/** Looks people up for the search box. */
export interface PeopleFinder {
  /** The first few people of one kind whose name or number matches. */
  find(unit: string, kind: PersonKind, term: string): Promise<FoundPerson[]>;
}
