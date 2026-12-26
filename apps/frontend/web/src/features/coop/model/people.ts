import type { CoopPerson } from "@cendekia/api-client/coop";

/** Somebody who can join or buy is staff or a pupil, never both. */
export const idOf = ({ staffId, studentId }: CoopPerson) => studentId ?? staffId ?? "";
