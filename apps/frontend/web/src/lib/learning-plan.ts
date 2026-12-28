import type { ChildPlan, GoalProgress, PlanAccommodation } from "@cendekia/api-client/inclusive";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

/** What support teachers and guardians both read of a plan. */
export type PlanContent = Omit<ChildPlan, "state" | "progress">;

export const helpKinds: Record<PlanAccommodation["kind"], () => string> = {
  content: m.lpl_kind_content,
  questions: m.lpl_kind_questions,
  tools: m.lpl_kind_tools,
  time: m.lpl_kind_time,
  place: m.lpl_kind_place,
  method: m.lpl_kind_method,
  other: m.lpl_kind_other,
};

export const goalLevels: Record<GoalProgress["level"], { name: () => string; tone: BadgeTone }> = {
  not_yet: { name: m.lpl_not_yet, tone: "neutral" },
  partly: { name: m.lpl_partly, tone: "info" },
  reached: { name: m.lpl_reached, tone: "success" },
};
