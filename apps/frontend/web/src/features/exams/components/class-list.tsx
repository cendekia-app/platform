import type { ExamPaper } from "@cendekia/api-client/exam";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Tag } from "@cendekia/ui/components/tag";
import { PlusIcon, UsersThreeIcon } from "@phosphor-icons/react";

import { sittingState, type SittingState } from "../model/paper";

const states: Record<SittingState, { tone: BadgeTone; label: () => string }> = {
  waiting: { tone: "neutral", label: m.exm_sitting_waiting },
  answers: { tone: "info", label: m.exm_sitting_answers },
  changed: { tone: "warning", label: m.exm_sitting_changed },
  sent: { tone: "success", label: m.exm_sitting_sent },
};

export function SittingBadge({ state }: { state: SittingState }) {
  const { tone, label } = states[state];
  return <Badge tone={tone}>{label()}</Badge>;
}

export const ScreenTag = () => <Tag>{m.exm_screen()}</Tag>;

/** The classes that take the exam; each opens its answers. */
export function ClassList({
  paper,
  onOpen,
  onGive,
}: {
  paper: ExamPaper;
  onOpen: (sitting: string) => void;
  onGive?: () => void;
}) {
  if (!paper.sittings.length)
    return (
      <Card>
        <EmptyState
          icon={<UsersThreeIcon />}
          title={m.exm_classes_empty()}
          description={onGive ? m.exm_classes_empty_hint() : undefined}
        />
      </Card>
    );
  return (
    <Card>
      <DataList
        columns={[
          { label: m.exm_class(), main: true },
          { label: m.exm_held_on(), width: "w-40", hide: "@lg" },
          { label: m.exm_answers_in(), width: "w-32", hide: "@lg" },
          { label: m.exm_status(), width: "w-44" },
        ]}
        rows={paper.sittings.map((sitting) => ({
          key: sitting.id,
          onClick: () => onOpen(sitting.id),
          cells: [
            <span key="class" className="flex min-w-0 flex-wrap items-center gap-2">
              {sitting.classGroupName}
              {sitting.screen && <ScreenTag />}
            </span>,
            formatDate(new Date(sitting.heldOn)),
            m.exm_pupils({ count: formatNumber(sitting.started) }),
            <SittingBadge key="state" state={sittingState(sitting)} />,
          ],
        }))}
      />
      {onGive && (
        <CardFooter>
          <Button onClick={onGive}>
            <PlusIcon aria-hidden />
            {m.exm_give_more()}
          </Button>
        </CardFooter>
      )}
    </Card>
  );
}
