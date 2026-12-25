/** The longest period one file holds (spec 0009 FR-014), both ends included. */
export const maxExportDays = 366;

/** How many days the period holds, both ends included. */
export const exportDays = (from: string, to: string) =>
  Math.round((Date.parse(to) - Date.parse(from)) / 86_400_000) + 1;
