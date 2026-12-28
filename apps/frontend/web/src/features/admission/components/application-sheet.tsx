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
import { Failure, FormDialog } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { admissionApi, keys } from "../hooks/admission-api";
import { familyFacts } from "../model/family-facts";
import { applicationForm, text } from "../model/form";
import { day, paperName, movesOf, pastState, stateOf, type Access } from "../model/intake";
import { ApplicationFields } from "./application-fields";
import { FormAnswersList } from "./form-answers";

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
  const [asking, ask] = useState<"edit" | "withdraw" | "decline">();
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
  /** The answers carry the version of the application, so both are read again. */
  const onAnswers = () => {
    void query.refetch();
    onChanged();
  };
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
      <ReasonDialog
        unit={unit}
        row={row}
        kind={asking === "decline" ? "decline" : "withdraw"}
        onSaved={saved(asking === "decline" ? m.adm_declined() : m.adm_withdrawn())}
        onClose={back}
      />
    );
  const moves = row && movesOf(row, can);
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
            {(data) => <Details unit={unit} wave={wave} row={data} can={can} onSaved={onAnswers} />}
          </ListState>
          <Failure text={accept.failure} />
        </SheetBody>
        {row && moves && (
          <ApplicationActions
            moves={moves}
            busy={accept.busy}
            ask={ask}
            accept={() => accept.run(row)}
          />
        )}
      </SheetContent>
    </Sheet>
  );
}
function ApplicationActions({
  moves,
  busy,
  ask,
  accept,
}: {
  moves: ReturnType<typeof movesOf>;
  busy: boolean;
  ask: (kind: "edit" | "withdraw" | "decline") => void;
  accept: () => void;
}) {
  if (!(moves.edit || moves.accept || moves.withdraw || moves.decline)) return null;
  return (
    <SheetFooter>
      {moves.withdraw && (
        <Button variant="danger" disabled={busy} onClick={() => ask("withdraw")}>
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
        <Button className="sm:ml-auto" variant="primary" loading={busy} onClick={accept}>
          {m.adm_accept()}
        </Button>
      )}
    </SheetFooter>
  );
}

function Details({
  unit,
  wave,
  row,
  can,
  onSaved,
}: {
  unit: string;
  wave: Intake;
  row: Application;
  can: Access;
  onSaved: () => void;
}) {
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const when = (at: string) => formatDateTime(new Date(at), { timeZone });
  const state = stateOf(row);
  const items: Fact[] = [
    { label: m.withdrawal_col_status(), value: <Badge tone={state.tone}>{state.text}</Badge> },
    { label: m.adm_number_label(), value: formatNumber(row.number) },
    ...(row.online ? [{ label: m.online_way(), value: m.online_way_online() }] : []),
    ...(row.offerUntil && ["offered", "expired"].includes(row.status)
      ? [{ label: m.adm_offer_until(), value: day(row.offerUntil), strong: true }]
      : []),
    ...familyFacts(row),
    ...(row.score === undefined ? [] : [{ label: m.adm_score(), value: formatNumber(row.score) }]),
  ];
  const history = [
    { key: "registered", to: "registered" as const, by: row.registered, reason: undefined },
    ...row.history.map((event, index) => ({ key: String(index), ...event })),
  ].toReversed();
  return (
    <div className="flex flex-col gap-6">
      <Facts items={items} />
      {!row.erased && (
        <FormAnswersList
          {...{ unit, can, onSaved }}
          id={row.id}
          read={(sensitive) => admissionApi.answers(unit, row.id, sensitive)}
          writable={movesOf(row, can).answers}
        />
      )}
      {wave.documents.length > 0 && !row.erased && (
        <section>
          <h3 className="mb-2 text-sm font-medium">{m.adm_documents_seen()}</h3>
          <ul className="divide-y rounded-lg border text-sm">
            {wave.documents.map((key) => (
              <DocumentRow
                key={key}
                name={paperName(key, wave.form?.ownPapers)}
                seen={row.seen.includes(key)}
              />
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
                {[event.by.family ? m.online_family() : event.by.name, when(event.by.at)]
                  .filter(Boolean)
                  .join(", ")}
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
    <FormDialog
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
    </FormDialog>
  );
}

function ReasonDialog({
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
    <FormDialog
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
    </FormDialog>
  );
}
