import type { Application, Intake, IntakeDocumentsItem } from "@cendekia/api-client/admission";
import { formatDateTime, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { CheckIcon, MinusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts, type Fact } from "~/components/display/fact-list";
import { Failure, FormSheet } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { admissionApi, keys } from "../hooks/admission-api";
import { applicationForm, relationships, text } from "../model/form";
import { day, documents, movesOf, pastState, stateOf, type Access } from "../model/intake";
import { ApplicationFields } from "./application-fields";

type Asking = "edit" | "withdraw" | "decline";

type Props = {
  unit: string;
  wave: Intake;
  id: string;
  can: Access;
  onChanged: () => void;
  onClose: () => void;
};

/** One family in the wave: where it stands, what was seen, and the step the office may take. */
export function ApplicationSheet({ unit, wave, id, can, onChanged, onClose }: Props) {
  const client = useQueryClient();
  const key = [...keys.inside(unit, wave.id), "application", id];
  const query = useQuery({
    queryKey: key,
    queryFn: () => admissionApi.application(unit, id),
    gcTime: 0,
  });
  const [asking, ask] = useState<Asking>();
  const saved = (message: string) => (next: Application) => {
    ask(undefined);
    toast.success(message);
    client.setQueryData(key, next);
    onChanged();
  };
  const accept = useCommand<Application, Application>({
    send: (_, row) => admissionApi.accept(unit, row),
    done: saved(m.adm_accepted()),
  });
  const row = query.data;
  const back = () => {
    ask(undefined);
    void query.refetch();
  };
  if (row && asking === "edit")
    return (
      <EditSheet unit={unit} wave={wave} row={row} onSaved={saved(m.adm_saved())} onClose={back} />
    );
  if (row && asking)
    return (
      <ReasonSheet
        unit={unit}
        row={row}
        kind={asking === "decline" ? "decline" : "withdraw"}
        onSaved={saved(asking === "decline" ? m.adm_declined() : m.adm_withdrawn())}
        onClose={back}
      />
    );
  return (
    <Sheet open onOpenChange={(visible) => !visible && !accept.busy && onClose()}>
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>
            {row ? (row.erased ? m.adm_erased() : row.name) : m.nav_applicants()}
          </SheetTitle>
        </SheetHeader>
        <SheetBody>
          <ListState query={query} explain={errorMessage}>
            {(data) => <Details unit={unit} wave={wave} row={data} />}
          </ListState>
          <Failure text={accept.failure} />
        </SheetBody>
        {row && <Moves row={row} can={can} accept={accept} ask={ask} />}
      </SheetContent>
    </Sheet>
  );
}

function Moves({
  row,
  can,
  accept,
  ask,
}: {
  row: Application;
  can: Access;
  accept: { busy: boolean; run: (row: Application) => void };
  ask: (move: Asking) => void;
}) {
  const moves = movesOf(row, can);
  if (!Object.values(moves).some(Boolean)) return null;
  return (
    <SheetFooter>
      {moves.withdraw && (
        <Button variant="danger" disabled={accept.busy} onClick={() => ask("withdraw")}>
          {m.adm_withdraw()}
        </Button>
      )}
      {moves.decline && (
        <Button variant="danger" onClick={() => ask("decline")}>
          {m.adm_decline()}
        </Button>
      )}
      {moves.edit && (
        <Button className="sm:ml-auto" variant="primary" onClick={() => ask("edit")}>
          {m.adm_edit()}
        </Button>
      )}
      {moves.accept && (
        <Button
          className="sm:ml-auto"
          variant="primary"
          loading={accept.busy}
          onClick={() => accept.run(row)}
        >
          {m.adm_accept()}
        </Button>
      )}
    </SheetFooter>
  );
}

function Details({ unit, wave, row }: { unit: string; wave: Intake; row: Application }) {
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const when = (at: string) => formatDateTime(new Date(at), { timeZone });
  const state = stateOf(row);
  const { child, guardian } = row;
  const items: Fact[] = [
    { label: m.withdrawal_col_status(), value: <Badge tone={state.tone}>{state.text}</Badge> },
    { label: m.adm_number_label(), value: formatNumber(row.number) },
    ...(row.offerUntil && ["offered", "expired"].includes(row.status)
      ? [{ label: m.adm_offer_until(), value: day(row.offerUntil), strong: true }]
      : []),
    ...(child
      ? [
          {
            label: m.staff_gender(),
            value: child.gender === "male" ? m.staff_male() : m.staff_female(),
          },
          {
            label: m.pupil_birthday(),
            value: [child.birthPlace, day(child.birthDate)].filter(Boolean).join(", "),
          },
          ...(child.previousSchool
            ? [{ label: m.adm_previous_school(), value: child.previousSchool }]
            : []),
          ...(child.nisn ? [{ label: m.pupil_nisn(), value: child.nisn }] : []),
        ]
      : []),
    ...(row.score === undefined ? [] : [{ label: m.adm_score(), value: formatNumber(row.score) }]),
    ...(guardian
      ? [
          {
            label: m.adm_guardian(),
            value: m.adm_guardian_as({
              name: guardian.name,
              relationship: relationships[guardian.relationship]().toLowerCase(),
            }),
          },
          { label: m.family_phone(), value: guardian.phone },
        ]
      : []),
  ];
  const history = [
    { key: "registered", to: "registered" as const, by: row.registered, reason: undefined },
    ...row.history.map((event, index) => ({ key: String(index), ...event })),
  ].toReversed();
  return (
    <div className="flex flex-col gap-6">
      <Facts items={items} />
      {wave.documents.length > 0 && !row.erased && (
        <section>
          <h3 className="mb-2 text-sm font-medium">{m.adm_documents_seen()}</h3>
          <ul className="divide-y rounded-lg border text-sm">
            {wave.documents.map((key) => (
              <DocumentRow key={key} name={documents[key]()} seen={row.seen.includes(key)} />
            ))}
          </ul>
        </section>
      )}
      <section>
        <h3 className="mb-2 text-sm font-medium">{m.adm_history()}</h3>
        <ol className="flex flex-col divide-y text-sm">
          {history.map((event) => (
            <li key={event.key} className="flex flex-col gap-0.5 py-2.5">
              <span className="font-medium">{pastState(event.to)}</span>
              <span className="text-muted-foreground">
                {[event.by.name, when(event.by.at)].filter(Boolean).join(", ")}
              </span>
              {event.reason && <span>{event.reason}</span>}
            </li>
          ))}
        </ol>
      </section>
    </div>
  );
}

function DocumentRow({ name, seen }: { name: string; seen: boolean }) {
  return (
    <li className="flex min-h-11 items-center justify-between gap-4 px-4 py-2.5">
      <span>{name}</span>
      <span
        className={
          seen
            ? "flex items-center gap-1.5 [&_svg]:text-success"
            : "flex items-center gap-1.5 text-warning-ink"
        }
      >
        {seen ? <CheckIcon aria-hidden /> : <MinusIcon aria-hidden />}
        {seen ? m.adm_seen() : m.adm_not_seen()}
      </span>
    </li>
  );
}

function EditSheet({
  unit,
  wave,
  row,
  onSaved,
  onClose,
}: Pick<Props, "unit" | "wave" | "onClose"> & {
  row: Application;
  onSaved: (row: Application) => void;
}) {
  const [seen, setSeen] = useState<IntakeDocumentsItem[]>(row.seen);
  return (
    <FormSheet
      wide
      title={m.adm_edit_title({ number: row.number })}
      submit={m.adm_save()}
      send={async (_, form) => admissionApi.correct(unit, row, applicationForm(form, seen, wave))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <ApplicationFields
          wave={wave}
          row={row}
          errors={errors}
          seen={seen}
          onSeen={setSeen}
          changed={changed}
        />
      )}
    </FormSheet>
  );
}

function ReasonSheet({
  unit,
  row,
  kind,
  onSaved,
  onClose,
}: {
  unit: string;
  row: Application;
  kind: "withdraw" | "decline";
  onSaved: (row: Application) => void;
  onClose: () => void;
}) {
  const declining = kind === "decline";
  return (
    <FormSheet
      title={
        declining
          ? m.adm_decline_title({ name: row.name })
          : m.adm_withdraw_title({ name: row.name })
      }
      description={declining ? m.adm_decline_about() : m.adm_withdraw_about()}
      submit={declining ? m.adm_decline() : m.adm_withdraw()}
      send={(_, form) =>
        admissionApi[declining ? "decline" : "withdraw"](unit, row, text(form, "reason"))
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors) => (
        <Field label={m.payout_reason()} hint={m.adm_reason_hint()} error={errors.reason}>
          <Input
            name="reason"
            required
            maxLength={200}
            pattern=".*\S.*"
            title={m.form_required()}
          />
        </Field>
      )}
    </FormSheet>
  );
}
