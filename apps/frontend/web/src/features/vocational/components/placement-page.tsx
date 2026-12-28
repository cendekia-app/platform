import type {
  InternshipEntry,
  PlacementVisit,
  VocationalPlacementPage,
} from "@cendekia/api-client/vocational";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import {
  BriefcaseIcon,
  ChecksIcon,
  ClipboardTextIcon,
  MapPinIcon,
  NotebookIcon,
  PencilSimpleIcon,
  PlusIcon,
  PrinterIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { Facts } from "~/components/display/fact-list";
import { InternshipMarks } from "~/components/display/internship-marks";
import { Failure } from "~/components/forms/form-sheet";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { useCommand } from "~/components/forms/use-command";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";
import { shortDay } from "~/lib/day-text";
import { entryStatuses, periodText, visitWays, workModes } from "~/lib/vocational";

import { keys, vocationalApi } from "../hooks/vocational-api";
import { lengthText } from "../model/length";
import { isOpen, placementStanding, unreadOf } from "../model/standing";
import { AssessmentSheet } from "./assessment-sheet";
import { type InternshipPaper, InternshipPaperSheet } from "./internship-papers";
import { PlacementSheet } from "./placement-sheet";
import { VisitSheet } from "./visit-sheet";

/** The office places pupils; the supervisor and the office follow them. */
export type PlacementAccess = { place: boolean; supervise: boolean };
type Props = { unit: string; id: string; can: PlacementAccess; onBack: () => void };

/** One pupil's internship: the journal, what the school did, and the mentor's assessment. */
export function PlacementPage(props: Props) {
  const { unit, id, onBack } = props;
  const query = useQuery({
    queryKey: keys.placement(unit, id),
    queryFn: () => vocationalApi.placement(unit, id),
    gcTime: 0,
  });
  if (query.data) return <OpenPlacement {...props} page={query.data} />;
  return (
    <LoadingPage query={query} title={m.voc_internship()} back={m.voc_back()} onBack={onBack} />
  );
}

type Asked =
  | { sheet: "change" | "cancel" | "assess" }
  | { sheet: "visit"; visit?: PlacementVisit }
  | { sheet: "paper"; paper: InternshipPaper };

function OpenPlacement({ unit, page, can, onBack }: Props & { page: VocationalPlacementPage }) {
  const client = useQueryClient();
  const [asked, ask] = useState<Asked>();
  const { today, name } = page;
  const standing = placementStanding(page, today);
  const supervises = can.supervise && page.mine;
  const close = () => ask(undefined);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.all(unit) });
    toast.success(text);
    close();
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.voc_back()} onBack={onBack}>
            {name}
          </BackTitle>
        }
        meta={[
          <Badge key="standing" tone={standing.tone}>
            {standing.name()}
          </Badge>,
        ]}
        actions={can.place && isOpen(page) && <PlacementActions onAsk={ask} />}
      />
      <Block className="grid items-start gap-3 @4xl:grid-cols-[2fr_3fr]">
        <div className="flex min-w-0 flex-col gap-3">
          <Card>
            <CardHeader icon={<BriefcaseIcon />} title={m.voc_internship()} />
            <div className="px-5 pb-3">
              <Facts items={factsOf(page)} />
            </div>
          </Card>
          <VisitsCard {...{ page, supervises }} onAsk={ask} />
          <AssessmentCard {...{ page, supervises }} onAsk={ask} />
        </div>
        <Journal
          {...{ unit, page }}
          reads={supervises}
          onRead={() => settle(m.voc_journal_marked())}
          onPrint={() => ask({ sheet: "paper", paper: "journal" })}
        />
      </Block>
      {asked && <PlacementSheets {...{ unit, page, asked }} onSaved={settle} onClose={close} />}
    </Page>
  );
}

type CardProps = {
  page: VocationalPlacementPage;
  supervises: boolean;
  onAsk: (asked: Asked) => void;
};

function PlacementActions({ onAsk }: Pick<CardProps, "onAsk">) {
  return (
    <>
      <Button
        variant="ghost"
        className="pointer-coarse:min-h-11"
        onClick={() => onAsk({ sheet: "cancel" })}
      >
        {m.voc_placement_cancel()}
      </Button>
      <Button className="pointer-coarse:min-h-11" onClick={() => onAsk({ sheet: "change" })}>
        <PencilSimpleIcon aria-hidden />
        {m.voc_placement_change()}
      </Button>
    </>
  );
}

function VisitsCard({ page, supervises, onAsk }: CardProps) {
  const { followed, starts, today } = page;
  const visits = supervises && isOpen(page) && starts <= today;
  const visit = visits && (
    <Button className="pointer-coarse:min-h-11" onClick={() => onAsk({ sheet: "visit" })}>
      <PlusIcon aria-hidden />
      {m.voc_visit_record()}
    </Button>
  );
  return (
    <Card>
      <CardHeader
        icon={<MapPinIcon />}
        title={m.voc_visits()}
        actions={followed.length > 0 && visit}
      />
      {followed.length > 0 ? (
        <Visits
          visits={followed}
          onChange={visits ? (item) => onAsk({ sheet: "visit", visit: item }) : undefined}
        />
      ) : (
        <EmptyState
          title={m.voc_visits_none()}
          description={supervises ? m.voc_visits_none_hint() : undefined}
          action={visit || undefined}
        />
      )}
    </Card>
  );
}

function AssessmentCard({ page, supervises, onAsk }: CardProps) {
  const { assessment, cancelReason, ends, today } = page;
  const assess = supervises && cancelReason === undefined && ends <= today && (
    <Button
      variant={assessment ? "secondary" : "primary"}
      className="pointer-coarse:min-h-11"
      onClick={() => onAsk({ sheet: "assess" })}
    >
      <PencilSimpleIcon aria-hidden />
      {m.voc_assess()}
    </Button>
  );
  return (
    <Card>
      <CardHeader
        icon={<ClipboardTextIcon />}
        title={m.voc_assessment()}
        actions={
          <>
            {cancelReason === undefined && (
              <PrintButton
                name={assessment ? m.voc_marks_print() : m.voc_marks_print_blank()}
                onClick={() => onAsk({ sheet: "paper", paper: "marks" })}
              />
            )}
            {assessment && assess}
          </>
        }
      />
      {assessment ? (
        <div className="px-5 pb-3">
          <InternshipMarks assessment={assessment} journal={page.journal} />
        </div>
      ) : (
        <EmptyState
          title={m.voc_assessment_none()}
          description={ends > today ? m.voc_assessment_wait() : undefined}
          action={assess || undefined}
        />
      )}
    </Card>
  );
}

function PlacementSheets({
  unit,
  page,
  asked,
  onSaved,
  onClose,
}: {
  unit: string;
  page: VocationalPlacementPage;
  asked: Asked;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  return (
    <>
      {asked.sheet === "change" && (
        <PlacementSheet
          {...{ unit, placement: page }}
          onSaved={() => onSaved(m.voc_placement_saved())}
          onClose={onClose}
        />
      )}
      {asked.sheet === "cancel" && (
        <ReasonDialog
          title={m.voc_placement_cancel()}
          about={m.voc_placement_cancel_about({ name: page.name })}
          action={m.voc_placement_cancel()}
          example={m.voc_placement_cancel_example()}
          send={(reason) => vocationalApi.cancelPlacement(unit, page.id, reason)}
          onDone={() => onSaved(m.voc_placement_cancelled())}
          onClose={onClose}
        />
      )}
      {asked.sheet === "visit" && (
        <VisitSheet
          {...{ unit, placement: page, visit: asked.visit }}
          onSaved={() => onSaved(m.voc_visit_saved())}
          onClose={onClose}
        />
      )}
      {asked.sheet === "paper" && (
        <InternshipPaperSheet {...{ unit, page }} paper={asked.paper} onClose={onClose} />
      )}
      {asked.sheet === "assess" && (
        <AssessmentSheet
          {...{ unit, placement: page }}
          onSaved={() => onSaved(m.voc_assess_saved())}
          onClose={onClose}
        />
      )}
    </>
  );
}

const PrintButton = ({ name, onClick }: { name: string; onClick: () => void }) => (
  <Button variant="ghost" className="pointer-coarse:min-h-11" onClick={onClick}>
    <PrinterIcon aria-hidden />
    {name}
  </Button>
);

const factsOf = (page: VocationalPlacementPage) =>
  [
    { label: m.voc_partner(), value: page.partner },
    { label: m.voc_address(), value: page.address },
    { label: m.voc_contact(), value: page.contact },
    { label: m.voc_period(), value: periodText(page) },
    { label: m.voc_length(), value: lengthText(page) },
    { label: m.pkl_mode(), value: workModes[page.mode]() },
    { label: m.pkl_mentor(), value: page.mentor },
    { label: m.voc_supervisor(), value: page.supervisor },
    { label: m.grd_reason(), value: page.cancelReason ?? "" },
  ].filter(({ value }) => value !== "");

const shownEntries = 10;

function Journal({
  unit,
  page,
  reads,
  onRead,
  onPrint,
}: {
  unit: string;
  page: VocationalPlacementPage;
  reads: boolean;
  onRead: () => void;
  onPrint: () => void;
}) {
  const [all, showAll] = useState(false);
  const { journal } = page;
  const unread = unreadOf(page).length;
  const command = useCommand<void, unknown>({
    send: () => vocationalApi.markRead(unit, page),
    done: onRead,
  });
  // Marking takes every unread entry, so all of them have to be in view first.
  const lastUnread = journal.findLastIndex(({ read }) => !read);
  const shown = all ? journal : journal.slice(0, Math.max(shownEntries, lastUnread + 1));
  return (
    <Card>
      <CardHeader
        icon={<NotebookIcon />}
        title={m.pkl_journal()}
        actions={
          journal.length > 0 && <PrintButton name={m.voc_journal_print()} onClick={onPrint} />
        }
      />
      {journal.length === 0 ? (
        <EmptyState
          icon={<NotebookIcon />}
          title={m.voc_journal_none()}
          description={m.voc_journal_none_hint()}
        />
      ) : (
        <ul className="divide-y divide-border px-5">
          {shown.map((entry) => (
            <Entry key={entry.day} entry={entry} />
          ))}
        </ul>
      )}
      {(shown.length < journal.length || (reads && unread > 0)) && (
        <div className="flex flex-wrap items-center gap-2 px-5 pt-2 pb-4">
          {reads && unread > 0 && (
            <Button
              variant="primary"
              className="pointer-coarse:min-h-11"
              loading={command.busy}
              onClick={() => command.run()}
            >
              <ChecksIcon aria-hidden />
              {m.voc_journal_mark({ count: formatNumber(unread) })}
            </Button>
          )}
          {shown.length < journal.length && (
            <Button className="pointer-coarse:min-h-11" onClick={() => showAll(true)}>
              {m.deposit_more()}
            </Button>
          )}
          <Failure text={command.failure} />
        </div>
      )}
    </Card>
  );
}

function Entry({ entry: { day, status, text, read } }: { entry: InternshipEntry }) {
  const { name, tone } = entryStatuses[status];
  return (
    <li className="flex flex-col gap-1 py-3 text-sm">
      <span className="flex flex-wrap items-center gap-2">
        <span className="font-medium">{shortDay(day)}</span>
        <Badge tone={tone}>{name()}</Badge>
        {!read && <Badge tone="info">{m.voc_unread()}</Badge>}
      </span>
      <span className="whitespace-pre-line">{text}</span>
    </li>
  );
}

const Visits = ({
  visits,
  onChange,
}: {
  visits: readonly PlacementVisit[];
  onChange?: (visit: PlacementVisit) => void;
}) => (
  <ul className="divide-y divide-border px-5 pb-2">
    {visits.map((visit) => (
      <li key={visit.day} className="flex items-start justify-between gap-3 py-3 text-sm">
        <span className="flex min-w-0 flex-col gap-1">
          <span className="font-medium">{shortDay(visit.day)}</span>
          <span className="text-muted-foreground">{visitWays[visit.way]()}</span>
          <span className="whitespace-pre-line">{visit.note}</span>
        </span>
        {onChange && (
          <Button
            variant="ghost"
            size="icon"
            className="pointer-coarse:size-11"
            aria-label={m.voc_visit_correct({ day: shortDay(visit.day) })}
            onClick={() => onChange(visit)}
          >
            <PencilSimpleIcon aria-hidden />
          </Button>
        )}
      </li>
    ))}
  </ul>
);
