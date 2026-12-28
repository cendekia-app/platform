import { createFileRoute, useNavigate } from "@tanstack/react-router";

import { ReportCardsPage } from "~/features/grading";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/assessment/report-cards";
function ReportCardsRoute() {
  const unit = useScopeUnit();
  const navigate = useNavigate();
  const can = {
    update: useCanWrite(path, "grading.report_card.update"),
    submit: useCanWrite(path, "grading.report_card.submit"),
    publish: useCanWrite(path, "grading.report_card.publish"),
    back: useCanWrite(path, "grading.report_card.return"),
  };
  return (
    <ReportCardsPage
      unit={unit}
      can={can}
      onBook={(semester, mapel) =>
        void navigate({
          to: "/assessment/gradebook",
          search: (kept) => ({ ...kept, semester, mapel }),
        })
      }
    />
  );
}
export const Route = createFileRoute("/assessment/report-cards")({ component: ReportCardsRoute });
