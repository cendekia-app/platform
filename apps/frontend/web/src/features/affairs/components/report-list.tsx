import type { ConductReport } from "@cendekia/api-client/affairs";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DataList } from "@cendekia/ui/components/data-list";
import { Tag } from "@cendekia/ui/components/tag";

import { OutcomeBadge } from "./outcome-badge";

const day = ({ happenedOn }: ConductReport) => formatDate(new Date(happenedOn));

/** Reports with the pupil in front, for the desk. */
export function ReportList({
  items,
  onOpen,
}: {
  items: readonly ConductReport[];
  onOpen: (report: ConductReport) => void;
}) {
  return (
    <DataList
      columns={[
        { label: m.aff_pupil(), main: true },
        { label: m.aff_class(), width: "w-20" },
        { label: m.aff_rule(), width: "w-56", hide: "@xl" },
        { label: m.aff_date(), width: "w-36", hide: "@2xl" },
        { label: m.aff_status(), width: "w-44" },
      ]}
      rows={items.map((report) => ({
        key: report.id,
        onClick: () => onOpen(report),
        cells: [
          <span key="pupil" className="flex min-w-0 flex-col items-start gap-1">
            {report.pupil.name || m.aff_gone()}
            <span className="font-normal text-muted-foreground @xl:hidden">
              {report.rule.title}
            </span>
            <Tag className="@sm:hidden">{report.className}</Tag>
          </span>,
          report.className,
          report.rule.title,
          day(report),
          <OutcomeBadge key="status" outcome={report.outcome} />,
        ],
      }))}
    />
  );
}

/** Reports of one pupil: the rule in front, and its points only once it is confirmed. */
export function PupilReports({ items }: { items: readonly ConductReport[] }) {
  return (
    <DataList
      columns={[
        { label: m.aff_rule(), main: true },
        { label: m.aff_date(), width: "w-36", hide: "@lg" },
        { label: m.aff_status(), width: "w-44", strong: true },
        { label: m.aff_points_label(), width: "w-12", align: "right", hide: "@md" },
      ]}
      rows={items.map((report) => ({
        key: report.id,
        cells: [
          report.rule.title,
          day(report),
          <OutcomeBadge key="status" outcome={report.outcome} />,
          report.outcome === "confirmed" ? formatNumber(report.rule.points) : "–",
        ],
      }))}
    />
  );
}
