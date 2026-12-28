import type { ExamProgress, ExamScreen, ExamSeatProgress } from "@cendekia/api-client/exam";
import { formatDateTime, formatNumber, formatTime, type TimeZone } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Notice } from "@cendekia/ui/components/notice";
import { Progress } from "@cendekia/ui/components/progress";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { cn } from "@cendekia/ui/lib/utils";
import { ImageIcon, ProjectorScreenIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { type CSSProperties, useEffect, useEffectEvent, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { examApi, keys } from "../hooks/exam-api";
import {
  answeredText,
  byNeed,
  endOf,
  signalsOf,
  workState,
  workStates,
  type WorkState,
} from "../model/progress";
import { LeakDialog } from "./leak-dialog";
import { SeatDialog } from "./seat-dialog";

/** Asks again while the page is open, so a teacher sees who starts and who finishes. */
const askAgain = 10_000;

type Shown = "all" | Exclude<WorkState, "absent">;

/** What a teacher keeps open during an exam on screen: the code to announce, and how far each pupil is. */
export function ProgressView({
  unit,
  sitting,
  screen,
  zone,
  editable,
  started,
  onMoved,
  onExtended,
}: {
  unit: string;
  sitting: string;
  screen: ExamScreen;
  zone: TimeZone;
  editable: boolean;
  /** How many had started when the page around this was read. */
  started: number;
  /** Somebody started since, so what may still be changed about the exam is out of date. */
  onMoved: () => void;
  onExtended: () => void;
}) {
  const client = useQueryClient();
  const key = keys.progress(unit, sitting);
  const query = useQuery({
    queryKey: key,
    queryFn: () => examApi.progress(unit, sitting),
    refetchInterval: askAgain,
    gcTime: 0,
  });
  const moved = useEffectEvent(onMoved);
  const now = query.data?.started ?? started;
  useEffect(() => {
    if (now !== started) moved();
  }, [now, started]);
  const [open, setOpen] = useState<string>();
  const items = query.data?.items ?? [];
  const held = items.filter((one) => workState(one) === "held");
  const pupil = items.find(({ studentId }) => studentId === open);
  const close = () => {
    setOpen(undefined);
    void client.invalidateQueries({ queryKey: key });
  };
  return (
    <>
      <HeldNotice held={held} onLook={editable ? setOpen : undefined} />
      <Board screen={query.data?.screen ?? screen} pupils={items} zone={zone} />
      <Card>
        <ListState
          query={query}
          explain={errorMessage}
          empty={query.data?.items.length === 0 && <EmptyState title={m.grd_no_pupils()} />}
        >
          {(progress) => (
            <Pupils progress={progress} zone={zone} onOpen={editable ? setOpen : undefined} />
          )}
        </ListState>
      </Card>
      {editable && screen.guard !== "none" && <Leak pupils={query.data?.items} />}
      {query.data && pupil && (
        <SeatDialog
          {...{ unit, pupil }}
          sitting={query.data}
          questions={query.data.questions}
          zone={zone}
          send={(minutes) =>
            examApi.extend(unit, query.data, { studentId: pupil.studentId, minutes })
          }
          onReleased={(next) => {
            client.setQueryData(key, next);
            setOpen(undefined);
            toast.success(m.exm_released({ name: pupil.name }));
          }}
          onSaved={(next) => {
            client.setQueryData(key, next);
            setOpen(undefined);
            onExtended();
            toast.success(m.exm_time_added({ name: pupil.name }));
          }}
          onClose={close}
        />
      )}
    </>
  );
}

function HeldNotice({
  held,
  onLook,
}: {
  held: readonly ExamSeatProgress[];
  onLook: ((student: string) => void) | undefined;
}) {
  const [first] = held;
  if (!first) return null;
  return (
    <Notice
      tone="warning"
      title={m.exm_held_waiting({ count: formatNumber(held.length) })}
      action={
        onLook && (
          <Button className="min-h-11" onClick={() => onLook(first.studentId)}>
            {m.exm_held_look()}
          </Button>
        )
      }
    />
  );
}

/** Finds back whose screen a picture shows. */
function Leak({ pupils }: { pupils: ExamSeatProgress[] | undefined }) {
  const [tracing, trace] = useState(false);
  return (
    <>
      <Button variant="ghost" className="min-h-11 self-start" onClick={() => trace(true)}>
        <ImageIcon aria-hidden />
        {m.exm_leak()}
      </Button>
      {tracing && pupils && <LeakDialog pupils={pupils} onClose={() => trace(false)} />}
    </>
  );
}

/** A pupil who works but is not heard from may have lost the connection. */
function Name({ pupil: { name, seat } }: { pupil: ExamSeatProgress }) {
  return (
    <span className="flex min-w-0 flex-col">
      {name}
      {seat && !seat.over && !seat.connected && (
        <span className="text-xs font-normal text-warning-ink">{m.exm_not_connected()}</span>
      )}
    </span>
  );
}

/** The code to announce, beside how far the class is. */
function Board({
  screen,
  pupils,
  zone,
}: {
  screen: ExamScreen;
  pupils: readonly ExamSeatProgress[];
  zone: TimeZone;
}) {
  const { guard, opensAt, closesAt } = screen;
  const [large, enlarge] = useState(false);
  const at = (moment: string) => formatDateTime(new Date(moment), { timeZone: zone });
  // Two groups of three are easier to copy from a board.
  const code = `${screen.code.slice(0, 3)} ${screen.code.slice(3)}`;
  const parts = shares
    .map(({ state, look }) => ({
      state,
      look,
      count: pupils.filter((one) => workState(one) === state).length,
    }))
    .filter(({ state, count }) => count || state !== "held");
  return (
    <Card sheetClassName="grid md:grid-cols-2">
      <div className="flex flex-col items-start gap-1 border-b bg-subtle p-5 md:border-r md:border-b-0 md:p-6">
        <p className="text-sm text-muted-foreground">{m.exm_code()}</p>
        <p className="text-4xl font-semibold tracking-widest tabular">{code}</p>
        {guard !== "none" && (
          <p className="text-sm text-muted-foreground">{m.exm_code_changes()}</p>
        )}
        <Button className="mt-3 min-h-11" onClick={() => enlarge(true)}>
          <ProjectorScreenIcon aria-hidden />
          {m.exm_code_large()}
        </Button>
      </div>
      <div className="flex flex-col justify-center gap-4 p-5 md:p-6">
        <div aria-hidden className="flex h-2 gap-0.5 overflow-hidden rounded-full bg-muted">
          {parts.map(
            ({ state, count, look }) =>
              count > 0 && (
                <span
                  key={state}
                  className={cn("grow-(--count)", look)}
                  style={{ "--count": count } as CSSProperties}
                />
              ),
          )}
        </div>
        <dl className="grid grid-cols-2 gap-x-6 gap-y-3 text-sm">
          {parts.map(({ state, count, look }) => (
            <div key={state} className="flex items-center gap-2">
              <span aria-hidden className={cn("size-2.5 rounded-full", look)} />
              <dt className="flex-1 text-muted-foreground">{workStates[state].label()}</dt>
              <dd className="font-semibold tabular">{formatNumber(count)}</dd>
            </div>
          ))}
        </dl>
        <p className="border-t pt-3 text-sm text-muted-foreground">
          {m.exr_window({ from: at(opensAt), to: at(closesAt) })}
        </p>
      </div>
      {large && (
        <Dialog open onOpenChange={enlarge}>
          <DialogContent size="lg" className="max-w-4xl" aria-describedby={undefined}>
            <DialogHeader>
              <DialogTitle>{m.exm_code()}</DialogTitle>
            </DialogHeader>
            <DialogBody className="grid min-h-64 place-items-center">
              <p className="text-6xl leading-none font-semibold tracking-wider whitespace-nowrap tabular sm:text-8xl lg:text-9xl">
                {code}
              </p>
            </DialogBody>
          </DialogContent>
        </Dialog>
      )}
    </Card>
  );
}

const shares = [
  { state: "finished", look: "bg-success" },
  { state: "working", look: "bg-primary" },
  { state: "held", look: "bg-warning" },
  { state: "waiting", look: "bg-border-strong" },
] as const;

/** How many questions have an answer, as a bar and in words. */
const Answered = ({ pupil, questions }: { pupil: ExamSeatProgress; questions: number }) => (
  <span className="flex w-full flex-col gap-1.5">
    {answeredText(pupil, questions)}
    <Progress aria-hidden size="sm" value={pupil.answered} max={questions} />
  </span>
);

function Pupils({
  progress,
  zone,
  onOpen,
}: {
  progress: ExamProgress;
  zone: TimeZone;
  onOpen?: (student: string) => void;
}) {
  const { items, questions } = progress;
  const [shown, show] = useState<Shown>("all");
  const [term, search] = useState("");
  const inState = (state: Shown) => items.filter((pupil) => workState(pupil) === state);
  const pupils = byNeed(shown === "all" ? items : inState(shown)).filter(({ name }) =>
    name.toLowerCase().includes(term.trim().toLowerCase()),
  );
  const option = (value: Exclude<Shown, "all">) => ({
    value,
    label: workStates[value].label(),
    count: inState(value).length,
  });
  const times = (pupil: ExamSeatProgress) =>
    pupil.seat ? formatTime(new Date(endOf(pupil.seat)), { timeZone: zone }) : "–";
  return (
    <>
      <Toolbar
        inset
        search={term}
        onSearch={search}
        placeholder={m.grd_search()}
        status={{
          value: shown,
          onChange: show,
          options: [
            { value: "all", label: m.grd_everyone() },
            option("waiting"),
            option("working"),
            ...(inState("held").length || shown === "held" ? [option("held")] : []),
            option("finished"),
          ],
        }}
      />
      {pupils.length ? (
        <DataList
          columns={[
            { label: m.grd_pupil(), main: true },
            { label: m.exm_answered(), width: "w-28", hide: "@xl" },
            { label: m.exm_end(), width: "w-28", hide: "@xl" },
            { label: m.exm_signals(), width: "w-32", hide: "@xl" },
            { label: m.exm_status(), width: "w-32" },
          ]}
          rows={pupils.map((pupil) => {
            const { tone, label } = workStates[workState(pupil)];
            return {
              key: pupil.studentId,
              onClick: onOpen && (() => onOpen(pupil.studentId)),
              cells: [
                <Name key="name" pupil={pupil} />,
                pupil.seat ? <Answered key="answered" {...{ pupil, questions }} /> : "–",
                times(pupil),
                pupil.seat ? formatNumber(signalsOf(pupil.seat)) : "–",
                <Badge key="state" tone={tone}>
                  {label()}
                </Badge>,
              ],
            };
          })}
        />
      ) : (
        <EmptyState title={term ? m.grd_no_match() : m.exm_nobody_here()} />
      )}
    </>
  );
}
