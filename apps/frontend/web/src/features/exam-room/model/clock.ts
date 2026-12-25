export const secondsUntil = (deadline: number, now: Date) =>
  Math.max(0, Math.ceil((deadline - now.getTime()) / 1000));

/** "1:05:09" or "05:09". */
export function clockText(seconds: number) {
  const two = (value: number) => String(value).padStart(2, "0");
  const hours = Math.floor(seconds / 3600);
  const rest = `${two(Math.floor((seconds % 3600) / 60))}:${two(seconds % 60)}`;
  return hours ? `${hours}:${rest}` : rest;
}
