/** The new choice within one class, with what was picked in the other classes kept. */
export const pickWithin = (
  all: readonly string[],
  shown: readonly string[],
  picked: readonly string[],
) => [...all.filter((id) => !shown.includes(id)), ...picked.filter((id) => shown.includes(id))];
