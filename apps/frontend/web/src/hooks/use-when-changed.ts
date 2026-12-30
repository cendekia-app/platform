import { useState } from "react";

/** Runs in the render in which a value first differs, so nothing is shown with what belonged to the old value. */
export function useWhenChanged(value: string | undefined, run: () => void) {
  const [seen, see] = useState(value);
  if (seen === value) return;
  see(value);
  run();
}
