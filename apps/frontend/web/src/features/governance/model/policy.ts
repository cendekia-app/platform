import type { FoundationPolicy } from "@cendekia/api-client/consolidation";
import { formatShortDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import type { Viewer } from "./reader";

type Read = Pick<FoundationPolicy, "state" | "receipts">;

/** An issued policy that the school of the reader has not confirmed. */
export const toConfirm = ({ state, receipts }: Read) =>
  state === "issued" && receipts.some(({ confirmedOn }) => !confirmedOn);

const confirmed = ({ receipts }: Pick<Read, "receipts">) =>
  receipts.filter(({ confirmedOn }) => confirmedOn).length;

/** What the state of a policy means for the one who reads it. */
export function policyMark(policy: Read, viewer: Viewer): { text: string; tone: BadgeTone } {
  if (policy.state === "draft") return { text: m.gov_draft(), tone: "neutral" };
  if (policy.state === "withdrawn") return { text: m.gov_withdrawn(), tone: "neutral" };
  if (viewer === "school") {
    const [own] = policy.receipts;
    return own?.confirmedOn
      ? { text: m.gov_read_on({ day: formatShortDate(own.confirmedOn) }), tone: "success" }
      : { text: m.gov_to_read(), tone: "warning" };
  }
  const done = confirmed(policy);
  const of = policy.receipts.length;
  return { text: m.gov_read_by({ done, of }), tone: done === of ? "success" : "info" };
}
