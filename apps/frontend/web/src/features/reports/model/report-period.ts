export type Period = { from: string; to: string };
export function validPeriod({ from, to }: Period, today: string) {
  const days = (Date.parse(to) - Date.parse(from)) / 86400000;
  return from.length === 10 && to.length === 10 && days >= 0 && days < 366 && to <= today;
}
