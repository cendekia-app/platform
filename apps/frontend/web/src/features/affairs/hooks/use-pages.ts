import { useState } from "react";

/** The pages somebody turned to in a list that is read by cursor. */
export function usePages() {
  const [cursors, turn] = useState<readonly string[]>([]);
  return {
    cursor: cursors.at(-1),
    first: () => turn([]),
    /** What the pager under the list does, given the cursor of the next page. */
    pager: (next: string | undefined) => ({
      previous: cursors.length ? () => turn(cursors.slice(0, -1)) : undefined,
      next: next ? () => turn([...cursors, next]) : undefined,
    }),
  };
}
