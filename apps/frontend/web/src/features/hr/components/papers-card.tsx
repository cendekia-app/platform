import type { StaffContract } from "@cendekia/api-client/hr";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { FileTextIcon } from "@phosphor-icons/react";

import { lastDay, paperLabel } from "../model/employee";
import { period } from "../model/period";
import { DetailSheet } from "./detail-sheet";

const paperIcon = <FileTextIcon />;

/** The contracts and decrees of one person, the latest first. */
export function PapersCard({
  papers,
  inForce,
  className,
  onOpen,
}: {
  papers: readonly StaffContract[];
  /** The paper in force today. */
  inForce?: string;
  className?: string;
  onOpen: (paper: StaffContract) => void;
}) {
  return (
    <Card className={className}>
      <CardHeader icon={paperIcon} title={m.hr_papers()} />
      {papers.length === 0 ? (
        <EmptyState title={m.hr_papers_empty()} />
      ) : (
        <DataList
          columns={[
            { label: m.hr_paper_kind(), main: true },
            { label: m.hr_number(), width: "w-44", hide: "@2xl" },
            { label: m.hr_state(), width: "w-36", strong: true },
          ]}
          rows={papers.map((paper) => ({
            key: paper.id,
            onClick: () => onOpen(paper),
            cells: [
              <span key="kind" className="flex min-w-0 flex-col">
                {paperLabel[paper.kind]()}
                <span className="font-normal text-muted-foreground">
                  {period(paper.startsOn, lastDay(paper))}
                </span>
              </span>,
              paper.number || "–",
              <Standing key="state" {...{ paper }} inForce={paper.id === inForce} />,
            ],
          }))}
        />
      )}
    </Card>
  );
}

function Standing({ paper, inForce }: { paper: StaffContract; inForce: boolean }) {
  if (inForce) return <Badge tone="success">{m.hr_in_force()}</Badge>;
  return paper.endedOn ? <Badge>{m.hr_ended_on()}</Badge> : "–";
}

export function PaperDetail({
  paper,
  canEdit,
  onEdit,
  onEnd,
  onClose,
}: {
  paper: StaffContract;
  canEdit: boolean;
  onEdit: () => void;
  onEnd: () => void;
  onClose: () => void;
}) {
  return (
    <DetailSheet
      title={paperLabel[paper.kind]()}
      items={[
        { label: m.hr_number(), value: paper.number || "–" },
        { label: m.hr_duty(), value: paper.duty || "–" },
        { label: m.hr_starts_on(), value: formatDate(paper.startsOn) },
        { label: m.hr_ends_on(), value: paper.endsOn ? formatDate(paper.endsOn) : "–" },
        ...(paper.endedOn
          ? [
              { label: m.hr_ended_on(), value: formatDate(paper.endedOn) },
              { label: m.hr_reason(), value: paper.endReason },
            ]
          : []),
      ]}
      actions={
        canEdit &&
        !paper.endedOn && (
          <>
            <Button onClick={onEnd}>{m.hr_end()}</Button>
            <Button variant="primary" onClick={onEdit}>
              {m.tt_edit()}
            </Button>
          </>
        )
      }
      onClose={onClose}
    />
  );
}
