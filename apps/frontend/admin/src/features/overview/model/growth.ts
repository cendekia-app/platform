/** How many records existed at the end of each of the last `months` months, counting the month of `today`. */
export function monthlyTotals(createdAt: string[], today: string, months = 12) {
  const [year = 0, month = 0] = today.split("-").map(Number);
  return Array.from({ length: months }, (_, index) => {
    const start = new Date(Date.UTC(year, month - months + index, 1));
    const next = new Date(Date.UTC(year, month - months + index + 1, 1)).toISOString();
    return { month: start, total: createdAt.filter((date) => date < next).length };
  });
}
