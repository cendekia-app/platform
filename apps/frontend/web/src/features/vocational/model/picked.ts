import type { ApiError } from "@cendekia/api-client";
import type { Enrolment } from "@cendekia/api-client/roster";

/** Pupils picked class by class: their ids in order, and the name of everybody seen so far. */
export type Picked = { ids: readonly string[]; names: ReadonlyMap<string, string> };

export const pickedFrom = (
  pupils: readonly { studentId: string; name: string }[] = [],
): Picked => ({
  ids: pupils.map(({ studentId }) => studentId),
  names: new Map(pupils.map(({ studentId, name }) => [studentId, name])),
});

export const pickMore = (
  { names }: Picked,
  ids: readonly string[],
  shown: readonly Enrolment[],
): Picked => ({
  ids,
  names: new Map([
    ...names,
    ...shown.map(({ studentId, studentName }) => [studentId, studentName] as const),
  ]),
});

/** Everybody picked, for the last look before sending. */
export const namesOf = ({ ids, names }: Picked) => ids.map((id) => names.get(id)).join(", ");

/** The server refuses a list by the place of one pupil in it; a person needs the name. */
export function refusedPupil(
  { errors, title }: Pick<ApiError, "errors" | "title">,
  { ids, names }: Picked,
) {
  const place = /^body\.studentIds\[(\d+)\]$/.exec(errors[0]?.location ?? "")?.[1];
  const name = place && names.get(ids[Number(place)] ?? "");
  return name ? `${name}: ${title}` : undefined;
}
