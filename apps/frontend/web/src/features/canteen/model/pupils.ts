import type { PocketPupil } from "@cendekia/api-client/canteen";

/** The choice that shows only pupils who left the school with money (0070 FR-017). */
export const whoLeft = "left";

export const classesOf = (pupils: readonly PocketPupil[]) =>
  [...new Set(pupils.flatMap(({ className }) => className || []))].toSorted((a, b) =>
    a.localeCompare(b, "id", { numeric: true }),
  );

export function filterPupils(pupils: readonly PocketPupil[], search: string, group: string) {
  const text = search.trim().toLowerCase();
  return pupils.filter(
    ({ name, className, leftSchool }) =>
      name.toLowerCase().includes(text) &&
      (group === "" || (group === whoLeft ? leftSchool : className === group)),
  );
}
