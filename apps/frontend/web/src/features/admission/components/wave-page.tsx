import type { Intake } from "@cendekia/api-client/admission";
import { formatDate, formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import {
  ArmchairIcon,
  ArrowLeftIcon,
  HourglassMediumIcon,
  ListChecksIcon,
  PencilSimpleIcon,
  UserCheckIcon,
  UserPlusIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { admissionApi, keys } from "../hooks/admission-api";
import { askedNames, paperNames, statementTitles } from "../model/form-plan";
import {
  languages,
  orders,
  seatsToMove,
  tasksOf,
  tracksBeside,
  waveName,
  waveState,
  type Access,
  type Move,
} from "../model/intake";
import { stepNames } from "../model/steps";
import { ApplicantsCard } from "./applicants-card";
import { ApplicationSheet } from "./application-sheet";
import { DecisionSheet } from "./decision-sheet";
import { EnrolSheet } from "./enrol-sheet";
import { IntakeSheet } from "./intake-sheet";
import { MoveSeatsDialog } from "./move-seats-dialog";
import { OfferSheet } from "./offer-sheet";
import { OnlineCard } from "./online-card";
import { PrintEmptyForm } from "./print-form";
import { ProposeSheet } from "./propose-sheet";
import { RegisterSheet } from "./register-sheet";
import { SeatMovesCard } from "./seat-moves-card";
import { SessionsCard } from "./sessions-card";
import { WaveDialog } from "./wave-dialog";

type Asking = Move | "register" | "edit" | "close" | "seats" | { application: string };

/** One wave: seats left, what it waits for, and every family in it. */
export function WavePage({
  unit,
  id,
  can,
  back,
}: {
  unit: string;
  id: string;
  can: Access;
  back: () => void;
}) {
  const client = useQueryClient();
  const wave = useQuery({
    queryKey: keys.wave(unit, id),
    queryFn: () => admissionApi.wave(unit, id),
  });
  // Only the principal moves seats, and only between tracks.
  const waves = useQuery({
    queryKey: keys.waves(unit),
    queryFn: () => admissionApi.waves(unit),
    enabled: can.publish && !!wave.data?.track,
  });
  const [asking, ask] = useState<Asking>();
  const [now] = useState(() => new Date());
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  /** Everything inside a wave moves together: one family's seat is another family's turn. */
  const refresh = (next?: Intake) => {
    if (next) client.setQueryData(keys.wave(unit, id), next);
    else void client.invalidateQueries({ queryKey: keys.wave(unit, id) });
    void client.invalidateQueries({ queryKey: keys.inside(unit, id) });
    void client.invalidateQueries({ queryKey: keys.waves(unit) });
  };
  const done = (message: string) => (next?: Intake) => {
    ask(undefined);
    toast.success(message);
    refresh(next);
  };
  /** A refused step often means somebody else moved first, so leaving a sheet reads the wave again. */
  const close = () => {
    ask(undefined);
    refresh();
  };
  const title = (name: string) => (
    <span className="flex items-center gap-2">
      <Button variant="ghost" size="icon" aria-label={m.adm_back()} onClick={back}>
        <ArrowLeftIcon aria-hidden />
      </Button>
      {name}
    </span>
  );
  const data = wave.data;
  if (!data)
    return (
      <Page>
        <PageHeader title={title(m.adm_wave())} />
        <Block>
          <Card>
            {wave.isError ? (
              <ErrorState title={errorMessage(wave.error)} onRetry={() => void wave.refetch()} />
            ) : (
              <SkeletonGroup className="flex flex-col gap-3 p-4">
                <Skeleton className="h-24" />
                <Skeleton className="h-12" />
                <Skeleton className="h-12" />
              </SkeletonGroup>
            )}
          </Card>
        </Block>
      </Page>
    );
  const state = waveState(data, formatIsoDate(now, { timeZone }));
  const register = can.register && data.takesApplicants && (
    <Button variant="primary" onClick={() => ask("register")}>
      <UserPlusIcon aria-hidden />
      {m.adm_register()}
    </Button>
  );
  const tracks = tracksBeside(data, waves.data);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={title(waveName(data))}
        meta={[
          <Badge key="state" tone={state.tone}>
            {state.label()}
          </Badge>,
          m.adm_grade_year({ grade: data.gradeLevelName, year: data.schoolYearName }),
          m.adm_range({ from: formatDate(data.opensOn), to: formatDate(data.endsOn) }),
        ]}
        actions={<WaveActions {...{ unit, can, data, ask, register, tracks }} />}
      />
      <WaveBody {...{ unit, can, data, ask }} refresh={() => refresh()} />
      {register && <ActionDock>{register}</ActionDock>}

      <WaveSheets {...{ unit, can, asking, done, close, refresh, data, tracks }} />
    </Page>
  );
}
function WaveBody({
  unit,
  can,
  data,
  ask,
  refresh,
}: {
  unit: string;
  can: Access;
  data: Intake;
  ask: (next: Asking) => void;
  refresh: () => void;
}) {
  const draft = data.status === "draft";
  return (
    <>
      {draft ? (
        <Tasks wave={data} can={can} onMove={ask} />
      ) : (
        <div className="grid gap-3 @4xl:grid-cols-5">
          <Block className={tasksOf(data, can).length ? "@4xl:col-span-3" : "@4xl:col-span-5"}>
            <div className="@container">
              <Figures wave={data} />
            </div>
          </Block>
          <Tasks className="@4xl:col-span-2" wave={data} can={can} onMove={ask} />
        </div>
      )}
      {can.online && !draft && (
        <Block>
          <OnlineCard
            unit={unit}
            wave={data}
            can={can}
            onChanged={refresh}
            onTaken={(application) => ask({ application })}
          />
        </Block>
      )}
      {!draft && !!data.steps?.length && (
        <Block>
          <SessionsCard unit={unit} wave={data} can={can} onChanged={refresh} />
        </Block>
      )}
      {!!data.seatMoves?.length && (
        <Block>
          <SeatMovesCard moves={data.seatMoves} />
        </Block>
      )}
      <Block>
        {draft ? (
          <Rules unit={unit} wave={data} />
        ) : (
          <ApplicantsCard unit={unit} wave={data} onOpen={(application) => ask({ application })} />
        )}
      </Block>
    </>
  );
}

function WaveActions({
  unit,
  can,
  data,
  ask,
  register,
  tracks,
}: {
  unit: string;
  tracks: Intake[];
  can: Access;
  data: Intake;
  ask: (next: Asking) => void;
  register: ReactNode;
}) {
  const draft = data.status === "draft";
  return (
    <>
      <PrintEmptyForm unit={unit} wave={data} />
      {can.publish && tracks.length > 0 && seatsToMove(data) > 0 && (
        <Button onClick={() => ask("seats")}>{m.adm_seats_move()}</Button>
      )}
      {can.prepare && draft && (
        <Button onClick={() => ask("edit")}>
          <PencilSimpleIcon aria-hidden />
          {m.adm_wave_edit()}
        </Button>
      )}
      {can.publish && data.status === "open" && (
        <Button onClick={() => ask("close")}>{m.adm_close()}</Button>
      )}
      {register && <span className="contents max-sm:hidden">{register}</span>}
    </>
  );
}
function WaveSheets({
  unit,
  can,
  asking,
  done,
  close,
  refresh,
  data,
  tracks,
}: {
  unit: string;
  tracks: Intake[];
  can: Access;
  asking: Asking | undefined;
  done: (message: string) => (next?: Intake) => void;
  close: () => void;
  refresh: (next?: Intake) => void;
  data: Intake;
}) {
  return (
    <>
      {(asking === "open" || asking === "close") && (
        <WaveDialog
          unit={unit}
          wave={data}
          kind={asking}
          onSaved={done(asking === "open" ? m.adm_opened() : m.adm_closed())}
          onClose={close}
        />
      )}
      {asking === "seats" && (
        <MoveSeatsDialog
          unit={unit}
          wave={data}
          tracks={tracks}
          onSaved={done(m.adm_seats_move_done())}
          onClose={close}
        />
      )}
      {asking === "edit" && (
        <IntakeSheet
          central={can.central}
          unit={unit}
          wave={data}
          onSaved={done(m.adm_saved())}
          onClose={close}
        />
      )}
      {asking === "register" && (
        <RegisterSheet
          unit={unit}
          wave={data}
          can={can}
          onSaved={() => refresh()}
          onClose={close}
        />
      )}
      {asking === "propose" && (
        <ProposeSheet unit={unit} wave={data} onSaved={done(m.adm_proposed())} onClose={close} />
      )}
      {asking === "decide" && (
        <DecisionSheet unit={unit} wave={data} can={can} onSaved={done} onClose={close} />
      )}
      {asking === "offer" && (
        <OfferSheet
          unit={unit}
          wave={data}
          onSaved={({ application, intake }) =>
            done(m.adm_offered({ name: application.name }))(intake)
          }
          onClose={close}
        />
      )}
      {asking === "enrol" && (
        <EnrolSheet unit={unit} wave={data} onSaved={refresh} onClose={close} />
      )}
      {typeof asking === "object" && (
        <ApplicationSheet
          unit={unit}
          wave={data}
          id={asking.application}
          can={can}
          onChanged={() => refresh()}
          onClose={close}
        />
      )}
    </>
  );
}

function Figures({ wave }: { wave: Intake }) {
  const { counts, seats, freeSeats } = wave;
  return (
    <FigureStrip
      items={[
        {
          icon: <ArmchairIcon />,
          label: m.adm_free_seats(),
          value: formatNumber(freeSeats),
          of: m.adm_of_seats({ seats: formatNumber(seats) }),
          meter: Math.round(((seats - freeSeats) / seats) * 100),
        },
        {
          icon: <ListChecksIcon />,
          label: m.adm_state_ready(),
          value: formatNumber(counts.ready),
          of: m.adm_of_registered({ count: formatNumber(counts.registered) }),
        },
        {
          icon: <HourglassMediumIcon />,
          label: m.adm_state_offered(),
          value: formatNumber(counts.offered),
          of: m.adm_of_reserve({ count: formatNumber(counts.reserve) }),
        },
        {
          icon: <UserCheckIcon />,
          label: m.adm_state_accepted(),
          value: formatNumber(counts.accepted),
          of: m.adm_of_enrolled({ count: formatNumber(counts.enrolled) }),
        },
      ]}
    />
  );
}

/** What the wave waits for, so nobody has to work out the next step from the counts. */
function Tasks({
  wave,
  can,
  onMove,
  className,
}: {
  wave: Intake;
  can: Access;
  onMove: (move: Move) => void;
  className?: string;
}) {
  const tasks = tasksOf(wave, can);
  if (!tasks.length) return null;
  return (
    <Block className={className}>
      <Card className="@container h-full">
        <CardHeader icon={false} title={m.adm_next()} />
        <ul className="divide-y px-5 pb-1.5">
          {tasks.map((task) => (
            <li
              key={task.key}
              className="flex min-h-14 flex-col gap-2 py-3 text-sm @sm:flex-row @sm:items-center @sm:gap-4"
            >
              <span className="min-w-0 flex-1">
                <span className="block font-medium">{task.text}</span>
                {task.note && <span className="block text-muted-foreground">{task.note}</span>}
              </span>
              {task.move && (
                <Button className="@max-sm:w-full" onClick={() => onMove(task.key)}>
                  {task.move}
                </Button>
              )}
            </li>
          ))}
        </ul>
      </Card>
    </Block>
  );
}

const list = (rows: readonly string[]) => rows.join(", ") || m.adm_form_none_asked();

/** What the principal reads before opening a wave: seats, order and papers cannot change after that. */
function Rules({ unit, wave }: { unit: string; wave: Intake }) {
  const catalogue = useQuery({
    queryKey: ["admission", unit, "form-catalogue"],
    queryFn: () => admissionApi.catalogue(unit),
  });
  const names = catalogue.data && askedNames(wave, catalogue.data);
  const own = wave.form?.ownPapers;
  const facts: { label: string; value: string; note?: string }[] = [
    { label: m.adm_seats(), value: formatNumber(wave.seats) },
    { label: m.adm_order(), value: orders[wave.order].label(), note: orders[wave.order].hint() },
    { label: m.adm_steps(), value: stepNames(wave.steps) },
    {
      label: m.adm_documents(),
      value: paperNames(wave.documents, own) || m.adm_no_documents(),
    },
    {
      label: m.adm_documents_later(),
      value: paperNames(wave.laterDocuments ?? [], own) || m.adm_no_documents(),
    },
    { label: m.adm_statements(), value: statementTitles(wave.form?.statements) },
    ...(names
      ? [
          { label: m.adm_form_asked_now(), value: list(names.now) },
          { label: m.adm_form_asked_later(), value: list(names.later) },
        ]
      : []),
    { label: m.adm_language(), value: languages[wave.language ?? "id"]() },
    ...(wave.information ? [{ label: m.adm_information(), value: wave.information }] : []),
    { label: m.adm_prepared_by(), value: wave.made.name ?? "-" },
  ];
  return (
    <Card>
      <CardHeader icon={false} title={m.adm_rules()} />
      <dl className="grid gap-x-8 gap-y-5 px-5 pt-2 pb-5 text-sm @2xl:grid-cols-2">
        {facts.map(({ label, value, note }) => (
          <div key={label} className="flex flex-col gap-1">
            <dt className="text-muted-foreground">{label}</dt>
            <dd>
              <span className="block font-medium">{value}</span>
              {note && <span className="block text-muted-foreground">{note}</span>}
            </dd>
          </div>
        ))}
      </dl>
    </Card>
  );
}
