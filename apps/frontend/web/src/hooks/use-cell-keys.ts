import { useRef, type KeyboardEvent } from "react";

const steps: Record<string, [row: number, column: number]> = {
  ArrowDown: [1, 0],
  ArrowUp: [-1, 0],
  ArrowRight: [0, 1],
  ArrowLeft: [0, -1],
};

/**
 * Enter and the arrow keys move between the fields of a table, as in a spreadsheet. Each field carries its place as
 * `data-cell="row:column"`; a place without a field is skipped.
 */
export function useCellKeys(rows: number, columns: number) {
  const table = useRef<HTMLTableElement>(null);
  function move(event: KeyboardEvent<HTMLInputElement>) {
    const input = event.currentTarget;
    const step =
      event.key === "Enter" ? (event.shiftKey ? steps.ArrowUp : steps.ArrowDown) : steps[event.key];
    if (!step || event.nativeEvent.isComposing) return;
    const [down, across] = step;
    // Inside a number the side arrows move the caret; at its edge, or with all of it selected, they change cell.
    const { selectionStart: from, selectionEnd: to, value } = input;
    const whole = from === 0 && to === value.length;
    if (across && !whole && !(from === to && from === (across > 0 ? value.length : 0))) return;
    event.preventDefault();
    let [row = 0, column = 0] = (input.dataset.cell ?? "").split(":").map(Number);
    while (row >= 0 && row < rows && column >= 0 && column < columns) {
      row += down;
      column += across;
      const next = table.current?.querySelector<HTMLInputElement>(`[data-cell="${row}:${column}"]`);
      if (next) return next.focus();
    }
  }
  return { table, move };
}
