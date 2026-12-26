import type { ExamPaperLine } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";

const states: Record<ExamPaperLine["status"], { tone: BadgeTone; label: () => string }> = {
  draft: { tone: "neutral", label: m.exm_status_draft },
  final: { tone: "success", label: m.exm_status_final },
};

export function PaperState({ status }: Pick<ExamPaperLine, "status">) {
  const { tone, label } = states[status];
  return <Badge tone={tone}>{label()}</Badge>;
}
