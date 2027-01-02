import { useRef, type KeyboardEvent } from "react";

const steps: Record<string, [row: number, column: number]> = {
  ArrowDown: [1, 0],
  ArrowUp: [-1, 0],
  ArrowRight: [0, 1],
  ArrowLeft: [0, -1],
};

function stepOf({ key, shiftKey, currentTarget }: KeyboardEvent) {
  if (key !== "Enter") return steps[key];
  if (!(currentTarget instanceof HTMLInputElement)) return undefined;
  return shiftKey ? steps.ArrowUp : steps.ArrowDown;
}

/** Inside a number the side arrows move the caret; at its edge, or with all of it selected, they change cell. */
export function leaves(cell: HTMLElement, across: number) {
  if (!(cell instanceof HTMLInputElement)) return true;
  const { selectionStart: from, selectionEnd: to, value } = cell;
  const whole = from === 0 && to === value.length;
  return whole || (from === to && from === (across > 0 ? value.length : 0));
}

/**
 * Enter and the arrow keys move between the fields of a table, as in a spreadsheet. Each field carries its place as
 * `data-cell="row:column"`; a place without a field is skipped. On a button Enter presses it instead.
 */
export function useCellKeys(rows: number, columns: number) {
  const table = useRef<HTMLTableElement>(null);
  function move(event: KeyboardEvent<HTMLElement>) {
    const input = event.currentTarget;
    const step = stepOf(event);
    if (!step || event.nativeEvent.isComposing) return;
    const [down, across] = step;
    if (across && !leaves(input, across)) return;
    event.preventDefault();
    let [row = 0, column = 0] = (input.dataset.cell ?? "").split(":").map(Number);
    while (row >= 0 && row < rows && column >= 0 && column < columns) {
      row += down;
      column += across;
      const next = table.current?.querySelector<HTMLElement>(`[data-cell="${row}:${column}"]`);
      if (next) {
        next.focus();
        return;
      }
    }
  }
  return { table, move };
}
