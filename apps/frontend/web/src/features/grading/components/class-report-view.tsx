import type { ClassReport, ReportPupil } from "@cendekia/api-client/grading";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { CalendarCheckIcon, FileTextIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import type { Semester } from "~/api/semesters";
import { ListState } from "~/components/directory/directory-card";
import { Steps } from "~/components/display/steps";
import { AskDialog, MissingDialog } from "~/components/forms/ask-dialog";
import { Failure } from "~/components/forms/form-sheet";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { useCommand } from "~/components/forms/use-command";
import { BackTitle } from "~/components/page/back-title";

import { gradingApi, keys } from "../hooks/grading-api";
import { fromRegister, pupilGap, shortcomings, stepStates } from "../model/report";
import { bookState, reportState } from "../model/state";
import { EntrySheet } from "./entry-sheet";

export type ReportAccess = { update: boolean; submit: boolean; publish: boolean; back: boolean };

type Props = {
  unit: string;
  semester: Semester;
  classGroup: string;
  can: ReportAccess;
  /** The semester switch, when this class is all the person sees. */
  picker?: ReactNode;
  onBack?: () => void;
  onCards: (pupil: string) => void;
  onBook: (teaching: string) => void;
};

/** One class on its way to printed report cards. */
export function ClassReportView(props: Props) {
  const { unit, semester, classGroup, picker, onBack } = props;
  const query = useQuery({
    queryKey: keys.report(unit, semester.id, classGroup),
    queryFn: () => gradingApi.report(unit, semester.id, classGroup),
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
  if (query.data) return <Report {...props} report={query.data} />;
  return (
    <Page>
      <PageHeader title={titled(m.nav_report_cards(), onBack)} actions={picker} />
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage}>
            {() => null}
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}

const titled = (title: string, onBack?: () => void) =>
  onBack ? (
    <BackTitle back={m.rep_back()} onBack={onBack}>
      {title}
    </BackTitle>
  ) : (
    title
  );

type Asking = "submit" | "short" | "publish" | "return" | ReportPupil;

function Report({
  unit,
  semester,
  report,
  can,
  picker,
  onBack,
  onCards,
  onBook,
}: Props & { report: ClassReport }) {
  const client = useQueryClient();
  const [asking, ask] = useState<Asking>();
  const key = keys.report(unit, semester.id, report.classGroupId);
  const name = report.classGroupName;
  const replace = (next: ClassReport) => {
    client.setQueryData(key, next);
    void client.invalidateQueries({ queryKey: keys.reports(unit, semester.id) });
    void client.invalidateQueries({ queryKey: keys.cards(unit, semester.id, report.classGroupId) });
  };
  const giveUp = () => {
    ask(undefined);
    void client.invalidateQueries({ queryKey: key });
  };
  const editable = report.mine && can.update && report.status === "draft";
  const missing = shortcomings(report);
  const step = nextStep(report, can);
  const lead = step && (
    <Button
      variant="primary"
      onClick={() => ask(step === "submit" && missing.length ? "short" : step)}
    >
      {step === "submit" ? m.rep_submit() : m.rep_publish()}
    </Button>
  );
  const first = report.items[0];
  const state = reportState(report);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={titled(m.rep_title({ name }), onBack)}
        meta={[
          <Badge key="state" tone={state.tone}>
            {state.label}
          </Badge>,
          ...(picker ? [] : [semester.name]),
          ...(report.mine || !report.homeroomName ? [] : [report.homeroomName]),
        ]}
        actions={
          <>
            {picker}
            {first && (
              <Button onClick={() => onCards(first.studentId)}>
                <FileTextIcon aria-hidden />
                {m.rep_view()}
              </Button>
            )}
            {can.back && report.status !== "draft" && (
              <Button onClick={() => ask("return")}>
                {report.status === "published" ? m.rep_reopen() : m.rep_return()}
              </Button>
            )}
            {lead && <span className="contents max-sm:hidden">{lead}</span>}
          </>
        }
      />
      <Standing report={report} publisher={can.publish} />
      <Block>
        <Card pad>
          <div className="@container">
            <Progress report={report} />
          </div>
        </Card>
      </Block>
      <Block className="grid items-start gap-3 @4xl:grid-cols-5">
        <BookCard report={report} onBook={onBook} />
        <Card className="@4xl:col-span-3">
          <CardHeader
            icon={false}
            title={m.rep_pupils()}
            actions={editable && <RegisterFill unit={unit} report={report} onSaved={replace} />}
          />
          <DataList
            columns={pupilColumns}
            empty={m.grd_no_pupils()}
            rows={report.items.map((pupil) => ({
              key: pupil.studentId,
              cells: pupilCells(pupil, report),
              onClick: () => (editable ? ask(pupil) : onCards(pupil.studentId)),
            }))}
          />
        </Card>
      </Block>
      {lead && <ActionDock>{lead}</ActionDock>}
      <Asked
        unit={unit}
        report={report}
        asking={asking}
        ask={ask}
        replace={replace}
        giveUp={giveUp}
      />
    </Page>
  );
}

const nextStep = ({ mine, status }: ClassReport, can: ReportAccess) => {
  if (mine && can.submit && status === "draft") return "submit";
  return can.publish && status === "submitted" ? "publish" : undefined;
};

/** Why the class came back, or whom it waits for. */
function Standing({ report, publisher }: { report: ClassReport; publisher: boolean }) {
  return (
    <>
      {report.returnReason && report.status === "draft" && (
        <Notice tone="warning" title={m.rep_returned_note({ reason: report.returnReason })} />
      )}
      {report.mine && report.status === "submitted" && !publisher && (
        <Notice title={m.rep_wait_submitted()} />
      )}
    </>
  );
}

function BookCard({ report, onBook }: { report: ClassReport; onBook: (teaching: string) => void }) {
  return (
    <Card className="@4xl:col-span-2">
      <CardHeader icon={false} title={m.rep_books()} />
      <DataList
        header={false}
        columns={bookColumns}
        empty={m.grd_class_empty()}
        rows={report.books.map((book) => {
          const at = bookState(book);
          return {
            key: book.teachingId,
            onClick: () => onBook(book.teachingId),
            cells: [
              <span key="name" className="min-w-0">
                <span className="block">{book.subjectName}</span>
                <span className="block text-xs font-normal text-muted-foreground">
                  {book.staffName ?? m.tch_gone()}
                </span>
              </span>,
              <Badge key="state" tone={at.tone}>
                {at.label}
              </Badge>,
            ],
          };
        })}
      />
    </Card>
  );
}

/** The sheet or question that was asked for. */
function Asked({
  unit,
  report,
  asking,
  ask,
  replace,
  giveUp,
}: {
  unit: string;
  report: ClassReport;
  asking: Asking | undefined;
  ask: (next?: Asking) => void;
  replace: (next: ClassReport) => void;
  giveUp: () => void;
}) {
  const name = report.classGroupName;
  const index = typeof asking === "object" ? position(report, asking) : -1;
  const close = () => ask(undefined);
  const done = (text: string) => (next: ClassReport) => {
    replace(next);
    close();
    toast.success(text);
  };
  return (
    <>
      {typeof asking === "object" && index >= 0 && (
        <EntrySheet
          key={asking.studentId}
          unit={unit}
          report={report}
          index={index}
          onGo={(next) => ask(report.items[next])}
          onSaved={(next) => {
            replace(next);
            toast.success(m.rep_saved({ name: asking.name }));
            ask(next.items[position(next, asking) + 1]);
          }}
          onClose={giveUp}
        />
      )}
      {asking === "short" && (
        <MissingDialog
          title={m.rep_submit_short({ name })}
          lines={shortcomings(report)}
          onClose={close}
        />
      )}
      {asking === "submit" && (
        <AskDialog
          title={m.rep_submit_ask({ name })}
          about={m.rep_submit_about({ count: formatNumber(report.items.length) })}
          action={m.rep_submit()}
          send={() => gradingApi.submit(unit, report)}
          onDone={done(m.rep_submitted())}
          onClose={giveUp}
        />
      )}
      {asking === "publish" && (
        <AskDialog
          title={m.rep_publish_ask({ name })}
          about={m.rep_publish_about({ count: formatNumber(report.items.length) })}
          action={m.rep_publish()}
          send={() => gradingApi.publish(unit, report)}
          onDone={done(m.rep_published({ name }))}
          onClose={giveUp}
        />
      )}
      {asking === "return" && (
        <Return unit={unit} report={report} onDone={done(m.rep_returned())} onClose={giveUp} />
      )}
    </>
  );
}

const position = (report: ClassReport, pupil: ReportPupil) =>
  report.items.findIndex(({ studentId }) => studentId === pupil.studentId);

function Return({
  unit,
  report,
  onDone,
  onClose,
}: {
  unit: string;
  report: ClassReport;
  onDone: (next: ClassReport) => void;
  onClose: () => void;
}) {
  const issued = report.status === "published";
  const { classGroupName: name } = report;
  return (
    <ReasonDialog
      title={issued ? m.rep_reopen_ask({ name }) : m.rep_return_ask({ name })}
      about={issued ? m.rep_reopen_about() : m.rep_return_about()}
      action={issued ? m.rep_reopen() : m.rep_return()}
      send={(reason) => gradingApi.reopen(unit, report, reason)}
      onDone={onDone}
      onClose={onClose}
    />
  );
}

const of = (done: number, all: number) =>
  m.grd_of({ done: formatNumber(done), all: formatNumber(all) });

function Progress({ report }: { report: ClassReport }) {
  const [scores = "next", fill = "next", check = "next"] = stepStates(report);
  const counted = report.items.filter((pupil) => !pupilGap(pupil, report)).length;
  return (
    <Steps
      items={[
        {
          label: m.rep_step_scores(),
          sub: of(report.subjectsHandedIn, report.subjects),
          state: scores,
        },
        { label: m.rep_step_fill(), sub: of(counted, report.items.length), state: fill },
        { label: m.rep_step_check(), state: check },
      ]}
    />
  );
}

const bookColumns: DataColumn[] = [
  { label: m.grd_subject(), main: true },
  { label: m.grd_status(), width: "w-32", align: "right", strong: true },
];
const pupilColumns: DataColumn[] = [
  { label: m.grd_pupil(), main: true },
  { label: m.rep_absence(), width: "w-28 @lg:w-52", strong: true },
  { label: m.rep_note(), width: "w-36", hide: "@2xl" },
];

function pupilCells(pupil: ReportPupil, report: ClassReport): ReactNode[] {
  const gap = pupilGap(pupil, report);
  return [
    <span key="name" className="flex min-w-0 items-center gap-2.5">
      <Avatar name={pupil.name} size="sm" aria-hidden className="max-sm:hidden" />
      <span className="min-w-0">{pupil.name}</span>
    </span>,
    gap ? (
      <span key="days" className="text-warning-ink">
        {gap}
      </span>
    ) : (
      <span key="days" className="font-normal">
        {m.rep_absence_short({
          sick: pupil.sick ?? 0,
          excused: pupil.excused ?? 0,
          unexcused: pupil.unexcused ?? 0,
        })}
      </span>
    ),
    pupil.note ? m.rep_note_done() : "–",
  ];
}

/** Fills in the days away of everyone the daily register already knows. */
function RegisterFill({
  unit,
  report,
  onSaved,
}: {
  unit: string;
  report: ClassReport;
  onSaved: (next: ClassReport) => void;
}) {
  const entries = fromRegister(report.items);
  const command = useCommand<void, ClassReport>({
    send: () => gradingApi.saveEntries(unit, report, entries),
    done: (next) => {
      onSaved(next);
      toast.success(m.rep_register_done({ count: formatNumber(entries.length) }));
    },
  });
  if (!entries.length) return null;
  return (
    <>
      <Failure text={command.failure} />
      <Button size="sm" loading={command.busy} onClick={() => command.run()}>
        <CalendarCheckIcon aria-hidden />
        {m.rep_register()}
      </Button>
    </>
  );
}
