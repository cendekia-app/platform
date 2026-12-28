/** Whose records a page reads: those of one unit, or, for the board, those of the whole foundation. */
export type Reader = { unit: string } | { foundation: string };

/** Which side reads. Only the office and the board see more than one school. */
export type Viewer = "office" | "school" | "board";

/** A list with what the page needs to know about its reader. */
export type Governed<T> = {
  items: readonly T[];
  schools: readonly { id: string; name: string }[];
  viewer: Viewer;
  today: string;
};
