import type { Application, Intake, IntakeDocumentsItem } from "@cendekia/api-client/admission";
import { formatDate, formatDateTime, formatNumber } from "@cendekia/i18n";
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
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts, type Fact } from "~/components/display/fact-list";
import { Failure, FormDialog } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { useLetterhead } from "~/hooks/use-letterhead";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { admissionApi, keys } from "../hooks/admission-api";
import { stepsApi } from "../hooks/steps-api";
import { deskApplicant } from "../model/applicant-facts";
import { familyFacts } from "../model/family-facts";
import { applicationForm, text } from "../model/form";
import { movesOf, pastState, stateOf, type Access } from "../model/intake";
import { stepName } from "../model/steps";
import { ApplicationFields } from "./application-fields";
import { ApplicationSteps, type StepMove } from "./application-steps";
import { AskDialog } from "./ask-dialog";
import { answersQuery, FormAnswersList } from "./form-answers";
import { PrintFilledForm } from "./print-form";
import { ReRegisterDialog, ReRegistration } from "./re-registration";
import { ResultDialog } from "./result-dialog";
import { PrintLetter } from "./result-letter";
import { SeenPapers } from "./seen-papers";

type Props = {
  unit: string;
  wave: Intake;
  id: string;
  can: Access;
  onChanged: () => void;
  onClose: () => void;
};

type Asking = "edit" | "withdraw" | "decline" | "re-register" | StepMove;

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
  /** The answers carry the version of the application, so both are read again. */
  const onAnswers = () => {
    void query.refetch();
    onChanged();
  };
  const back = () => {
    ask(undefined);
    void query.refetch();
  };
  if (row && asking) return <Step {...{ unit, wave, row, asking, saved }} onClose={back} />;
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
            {(data) => (
              <Details
                unit={unit}
                wave={wave}
                row={data}
                can={can}
                onSaved={onAnswers}
                onMove={ask}
              />
            )}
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
/** The dialog of the step the office takes with an application. */
function Step({
  unit,
  wave,
  row,
  asking,
  saved,
  onClose,
}: Pick<Props, "unit" | "wave" | "onClose"> & {
  row: Application;
  asking: Asking;
  saved: (message: string) => (next: Application) => void;
}) {
  if (asking === "edit")
    return <EditSheet {...{ unit, wave, row, onClose }} onSaved={saved(m.adm_saved())} />;
  if (asking === "re-register")
    return (
      <ReRegisterDialog
        {...{ unit, wave, row, onClose }}
        onSaved={saved(m.adm_reregister_saved())}
      />
    );
  if (typeof asking === "object")
    return <StepDialog {...{ unit, row, onClose }} {...asking} onSaved={saved} />;
  const declining = asking === "decline";
  return (
    <ReasonDialog
      title={
        declining
          ? m.adm_decline_title({ name: row.name })
          : m.adm_withdraw_title({ name: row.name })
      }
      about={declining ? m.adm_decline_about() : m.adm_withdraw_about()}
      submit={declining ? m.adm_decline() : m.adm_withdraw()}
      send={(reason) => admissionApi[declining ? "decline" : "withdraw"](unit, row, reason)}
      onSaved={saved(declining ? m.adm_declined() : m.adm_withdrawn())}
      onClose={onClose}
    />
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

function factsOf(row: Application): Fact[] {
  const state = stateOf(row);
  return [
    { label: m.withdrawal_col_status(), value: <Badge tone={state.tone}>{state.text}</Badge> },
    { label: m.adm_number_label(), value: formatNumber(row.number) },
    ...(row.online ? [{ label: m.online_way(), value: m.online_way_online() }] : []),
    ...(row.offerUntil && ["offered", "expired"].includes(row.status)
      ? [{ label: m.adm_offer_until(), value: formatDate(row.offerUntil), strong: true }]
      : []),
    ...familyFacts(row),
    ...(row.score === undefined ? [] : [{ label: m.adm_score(), value: formatNumber(row.score) }]),
  ];
}

function Details({
  unit,
  wave,
  row,
  can,
  onSaved,
  onMove,
}: {
  unit: string;
  wave: Intake;
  row: Application;
  can: Access;
  onSaved: () => void;
  onMove: (move: "re-register" | StepMove) => void;
}) {
  const school = useLetterhead(unit).data;
  const answers = useQuery({ ...answersQuery(unit, row.id), enabled: !row.erased });
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const when = (at: string) => formatDateTime(new Date(at), { timeZone });
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col items-start gap-3">
        <Facts className="w-full" items={factsOf(row)} />
        {!row.erased && (
          <div className="flex flex-wrap gap-2">
            <PrintLetter
              signed
              {...deskApplicant(row, wave)}
              school={school}
              status={row.status}
              decidedOn={row.decidedOn}
              offerUntil={row.offerUntil}
              reservePlace={row.reservePlace}
              papers={wave.laterDocuments ?? []}
              ownPapers={wave.form?.ownPapers}
            />
            <PrintFilledForm {...{ unit, wave, row }} answers={answers.data} />
          </div>
        )}
      </div>
      {["accepted", "enrolled"].includes(row.status) && !row.erased && (
        <ReRegistration
          wave={wave}
          row={row}
          onNote={movesOf(row, can).reRegister ? () => onMove("re-register") : undefined}
        />
      )}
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
          <SeenPapers papers={wave.documents} wave={wave} row={row} />
        </section>
      )}
      {row.steps.length > 0 && !row.erased && (
        <ApplicationSteps {...{ unit, wave, row, can, onMove }} />
      )}
      <History row={row} when={when} />
    </div>
  );
}

function History({ row, when }: { row: Application; when: (at: string) => string }) {
  const history = [
    { key: "registered", to: "registered" as const, by: row.registered, reason: undefined },
    ...row.history.map((event, index) => ({ key: String(index), ...event })),
  ].toReversed();
  return (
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

/** One step of the selection: its result, letting the child skip it, or taking a result back. */
function StepDialog({
  unit,
  row,
  move,
  step: { kind, marked, result },
  onSaved,
  onClose,
}: StepMove & {
  unit: string;
  row: Application;
  onSaved: (message: string) => (row: Application) => void;
  onClose: () => void;
}) {
  const step = stepName(kind);
  if (move === "record")
    return (
      <ResultDialog
        unit={unit}
        child={row}
        step={kind}
        marked={marked}
        result={result}
        // The result carries no application, so the application is read again.
        onSaved={() => {
          toast.success(m.adm_result_saved({ name: row.name }));
          onClose();
        }}
        onClose={onClose}
      />
    );
  if (move === "void")
    return (
      <AskDialog
        danger
        title={m.adm_result_void_ask({ step })}
        about={m.adm_result_void_about()}
        submit={m.adm_result_void()}
        send={() => stepsApi.takeBack(unit, row, kind)}
        onSaved={onSaved(m.adm_result_voided())}
        onClose={onClose}
      />
    );
  return (
    <ReasonDialog
      title={m.adm_waive_title({ step })}
      about={m.adm_waive_about({ name: row.name })}
      submit={m.adm_waive()}
      send={(reason) => stepsApi.waive(unit, row, kind, reason)}
      onSaved={onSaved(m.adm_waived())}
      onClose={onClose}
    />
  );
}

function ReasonDialog({
  title,
  about,
  submit,
  send,
  onSaved,
  onClose,
}: {
  title: string;
  about: string;
  submit: string;
  send: (reason: string) => Promise<Application>;
  onSaved: (row: Application) => void;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={title}
      description={about}
      submit={submit}
      send={(_, form) => send(text(form, "reason"))}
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
