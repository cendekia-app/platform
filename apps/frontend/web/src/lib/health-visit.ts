import type { HealthVisit } from "@cendekia/api-client/boarding";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { shortPlainDay } from "./day-text";

export const outcomes: Record<HealthVisit["outcome"], { name: () => string; tone: BadgeTone }> = {
  well: { name: m.hpo_well, tone: "success" },
  rest: { name: m.hpo_rest, tone: "info" },
  referred: { name: m.hpo_referred, tone: "warning" },
};

/** How a visit to the health post ended, with the day or the place that belongs to it. */
export function outcomeLine({ outcome, restUntil, facility }: HealthVisit): string {
  const rest = restUntil && m.hpo_rest_until({ day: shortPlainDay(restUntil) });
  if (outcome === "referred")
    return [m.hpo_referred_to({ place: facility }), rest].filter(Boolean).join(". ");
  return rest || outcomes[outcome].name();
}
