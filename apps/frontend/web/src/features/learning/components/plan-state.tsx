import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";

/** Whether the plan has its goals, steps and assessment. */
export const PlanState = ({ complete }: { complete: boolean }) => (
  <Badge tone={complete ? "success" : "warning"}>
    {complete ? m.lrn_complete() : m.lrn_incomplete()}
  </Badge>
);
