import type { OnwardChild } from "@cendekia/api-client/admission";
import { formatDate } from "@cendekia/i18n";

export const dayText = (iso: string) => formatDate(new Date(iso));

/** Waves the child is not in yet. After a withdrawal the child may go again (0057 BR-004). */
export function openWaves({ waves, applications }: Pick<OnwardChild, "waves" | "applications">) {
  const taken = new Set(
    applications.flatMap(({ intakeId, state }) => (state === "withdrawn" ? [] : [intakeId])),
  );
  return waves.filter(({ id }) => !taken.has(id));
}
