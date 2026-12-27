import type { FeeAuthority } from "@cendekia/api-client/org";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

export type FeeKind = FeeAuthority["allowedFeeKinds"][number];
export const feeKinds: Record<FeeKind, () => string> = {
  spp: m.fee_kind_spp,
  admission: m.fee_kind_admission,
  reenrolment: m.fee_kind_reenrolment,
  activity: m.fee_kind_activity,
};
export const dayText = (day: string) => formatDate(new Date(`${day}T12:00:00+07:00`));

/** The rule a school collects under now, the one waiting for a second person, and what came before. */
export function sortRules(rules: FeeAuthority[]) {
  const latest = rules.find(({ status }) => status !== "proposed" && status !== "rejected");
  return {
    waiting: rules.find(({ status }) => status === "proposed"),
    current: latest?.status === "approved" ? latest : undefined,
    past: rules.filter((rule) => rule.status !== "proposed" && rule !== latest),
    latest,
  };
}

/** Where a rule stands on a day; an approved rule outside its dates allows nothing. */
export function standing(
  rule: Pick<FeeAuthority, "status" | "validFrom" | "validThrough"> | undefined,
  today: string,
): { label: string; tone: BadgeTone } {
  if (!rule) return { label: m.console_fee_rule_none(), tone: "neutral" };
  if (rule.status === "proposed") return { label: m.console_fee_rule_waiting(), tone: "warning" };
  if (rule.status === "rejected") return { label: m.console_fee_rule_rejected(), tone: "neutral" };
  if (rule.status === "revoked") return { label: m.console_fee_rule_stopped(), tone: "danger" };
  if (today < rule.validFrom) return { label: m.console_fee_rule_later(), tone: "info" };
  if (today > rule.validThrough) return { label: m.console_fee_rule_ended(), tone: "danger" };
  return { label: m.console_fee_rule_active(), tone: "success" };
}
