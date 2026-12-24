import type { ConductReport } from "@cendekia/api-client/affairs";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";

import { Facts } from "~/components/display/fact-list";
import { Told } from "~/components/display/told";

import { OutcomeBadge } from "./outcome-badge";

/** One report as it stands, with what the reader may do about it. */
export function ReportDetail({
  report,
  onEdit,
  onConclude,
  onRecord,
  onClose,
}: {
  report: ConductReport;
  /** Each is absent when the reader may not do it. */
  onEdit?: () => void;
  onConclude?: () => void;
  onRecord?: () => void;
  onClose: () => void;
}) {
  const { pupil, className, rule, outcome, guidance } = report;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{pupil.name || m.aff_gone()}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-4">
          <Facts
            items={[
              { label: m.aff_status(), value: <OutcomeBadge outcome={outcome} /> },
              { label: m.aff_class(), value: className },
              { label: m.aff_rule(), value: rule.title },
              { label: m.aff_points_label(), value: formatNumber(rule.points) },
              { label: m.aff_date(), value: formatDate(new Date(report.happenedOn)) },
              { label: m.aff_by(), value: report.recordedByName ?? m.tch_gone() },
              ...(outcome
                ? [
                    {
                      label: m.aff_conduct_concluded_by(),
                      value: report.concludedByName ?? m.tch_gone(),
                    },
                  ]
                : []),
            ]}
          />
          <dl className="flex flex-col gap-3 text-sm">
            <Told name={m.aff_conduct_what()} text={report.note} />
            {guidance && <Told name={m.aff_guidance()} text={guidance} />}
          </dl>
          {onRecord && (
            <Button className="self-start" onClick={onRecord}>
              {m.aff_record_open()}
            </Button>
          )}
        </SheetBody>
        {(onEdit || onConclude) && (
          <SheetFooter>
            {onEdit && <Button onClick={onEdit}>{m.tt_edit()}</Button>}
            {onConclude && (
              <Button className="sm:ml-auto" variant="primary" onClick={onConclude}>
                {outcome ? m.aff_conduct_conclude_again() : m.aff_conduct_conclude()}
              </Button>
            )}
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}
