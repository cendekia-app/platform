import type { ExamProgress, ExamScreen, ExamSeatProgress } from "@cendekia/api-client/exam";
import { formatDateTime, formatNumber, formatTime, type TimeZone } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Notice } from "@cendekia/ui/components/notice";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { ImageIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";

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
  onExtended,
}: {
  unit: string;
  sitting: string;
  screen: ExamScreen;
  zone: TimeZone;
  editable: boolean;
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
  const [open, setOpen] = useState<string>();
  const [tracing, trace] = useState(false);
  const held = query.data?.items.filter((one) => workState(one) === "held") ?? [];
  const pupil = query.data?.items.find(({ studentId }) => studentId === open);
  const close = () => {
    setOpen(undefined);
    void client.invalidateQueries({ queryKey: key });
  };
  return (
    <>
      {held.length > 0 && (
        <Notice
          tone="warning"
          title={m.exm_held_waiting({ count: formatNumber(held.length) })}
          action={
            editable && (
              <Button className="min-h-11" onClick={() => setOpen(held[0]?.studentId)}>
                {m.exm_held_look()}
              </Button>
            )
          }
        />
      )}
      <CodeCard screen={query.data?.screen ?? screen} zone={zone} />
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
      {editable && screen.guard !== "none" && (
        <Button variant="ghost" className="min-h-11 self-start" onClick={() => trace(true)}>
          <ImageIcon aria-hidden />
          {m.exm_leak()}
        </Button>
      )}
      {tracing && query.data && (
        <LeakDialog pupils={query.data.items} onClose={() => trace(false)} />
      )}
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

function CodeCard({ screen, zone }: { screen: ExamScreen; zone: TimeZone }) {
  const { code, guard, opensAt, closesAt } = screen;
  const at = (moment: string) => formatDateTime(new Date(moment), { timeZone: zone });
  return (
    <Card>
      <CardBody className="grid gap-4 pt-5 sm:grid-cols-2 sm:items-center">
        <div>
          <p className="text-sm text-muted-foreground">{m.exm_code()}</p>
          {/* Two groups of three are easier to copy from a board. */}
          <p className="text-4xl font-semibold tracking-widest tabular">
            {code.slice(0, 3)} {code.slice(3)}
          </p>
          {guard !== "none" && (
            <p className="text-sm text-muted-foreground">{m.exm_code_changes()}</p>
          )}
        </div>
        <Facts
          items={[
            { label: m.exm_opens(), value: at(opensAt) },
            { label: m.exm_closes(), value: at(closesAt) },
          ]}
        />
      </CardBody>
    </Card>
  );
}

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
        className="border-b"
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
                pupil.seat ? answeredText(pupil, questions) : "–",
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
