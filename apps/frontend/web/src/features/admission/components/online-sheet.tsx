import type { IntakeDocumentsItem, OnlineForm } from "@cendekia/api-client/admission";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { ImageBrokenIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { CheckList } from "~/components/forms/check-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { onlineApi, onlineKeys } from "../hooks/online-api";
import { familyFacts } from "../model/family-facts";
import { text } from "../model/form";
import { paperName, type Access } from "../model/intake";
import { formMoves, formStates } from "../model/online";
import { FormAnswersList } from "./form-answers";
import { NewCodeDialog } from "./new-code-dialog";

type Asking = "take" | "sendBack" | "refuse" | "renewCode";
type Props = {
  unit: string;
  wave: string;
  id: string;
  can: Access;
  onChanged: () => void;
  /** The form became this application. */
  onTaken: (application: string) => void;
  onClose: () => void;
};

/** One form a family sent: what it says, the photos, and the answer of the office. */
export function OnlineSheet({ unit, wave, id, can, onChanged, onTaken, onClose }: Props) {
  const client = useQueryClient();
  const key = [...onlineKeys.forms(unit, wave), id];
  const query = useQuery({
    queryKey: key,
    queryFn: () => onlineApi.form(unit, id),
    gcTime: 0,
  });
  const [asking, ask] = useState<Asking>();
  const form = query.data;
  const saved = (message: string) => (next: OnlineForm) => {
    ask(undefined);
    toast.success(message);
    client.setQueryData(key, next);
    onChanged();
  };
  /** Somebody may have answered in the meantime, so a closed question reads the form again. */
  const back = () => {
    ask(undefined);
    void query.refetch();
  };
  if (form && asking === "take")
    return (
      <TakeSheet
        unit={unit}
        form={form}
        onSaved={(next) => {
          saved(m.online_took())(next);
          if (next.applicationId) onTaken(next.applicationId);
        }}
        onClose={back}
      />
    );
  if (form && (asking === "sendBack" || asking === "refuse"))
    return (
      <AnswerSheet
        unit={unit}
        form={form}
        answer={asking}
        onSaved={saved(asking === "refuse" ? m.online_refused_done() : m.online_sent_back())}
        onClose={back}
      />
    );
  const moves = form && formMoves(form, can);
  return (
    <Sheet open onOpenChange={(visible) => !visible && onClose()}>
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>
            {form ? (form.erased ? m.adm_erased() : form.name) : m.online_title()}
          </SheetTitle>
        </SheetHeader>
        <SheetBody>
          <ListState query={query} explain={errorMessage}>
            {(data) => <Details unit={unit} form={data} can={can} />}
          </ListState>
          {moves?.renewCode && (
            <div className="mt-6 flex flex-wrap items-center justify-between gap-2 border-t pt-4 text-sm">
              <span className="text-muted-foreground">{m.online_code_lost()}</span>
              <Button onClick={() => ask("renewCode")}>{m.online_new_code()}</Button>
            </div>
          )}
        </SheetBody>
        <OnlineActions moves={moves} ask={ask} />
        {form && asking === "renewCode" && (
          <NewCodeDialog
            name={form.name}
            renew={() => onlineApi.renewCode(unit, form)}
            onClose={back}
          />
        )}
      </SheetContent>
    </Sheet>
  );
}
function OnlineActions({
  moves,
  ask,
}: {
  moves: ReturnType<typeof formMoves> | undefined;
  ask: (kind: Asking) => void;
}) {
  if (!moves?.take) return null;
  return (
    <SheetFooter>
      <Button variant="danger" onClick={() => ask("refuse")}>
        {m.adm_decline()}
      </Button>
      {moves.sendBack && (
        <Button className="sm:ml-auto" onClick={() => ask("sendBack")}>
          {m.online_send_back()}
        </Button>
      )}
      <Button
        className={moves.sendBack ? undefined : "sm:ml-auto"}
        variant="primary"
        onClick={() => ask("take")}
      >
        {m.online_take()}
      </Button>
    </SheetFooter>
  );
}

function Details({ unit, form, can }: { unit: string; form: OnlineForm; can: Access }) {
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const state = formStates[form.state];
  const undecided = form.state === "waiting" || form.state === "returned";
  return (
    <div className="flex flex-col gap-6">
      {form.possibleDouble && undecided && (
        <Notice tone="warning" title={m.online_double()}>
          {m.online_double_about()}
        </Notice>
      )}
      <Facts
        items={[
          {
            label: m.withdrawal_col_status(),
            value: <Badge tone={state.tone}>{state.label()}</Badge>,
          },
          { label: m.online_sent_at(), value: formatDateTime(new Date(form.sentAt), { timeZone }) },
          ...(form.fromSchool ? [{ label: m.online_from(), value: form.fromSchool }] : []),
          ...(form.reason ? [{ label: m.online_told_family(), value: form.reason }] : []),
          ...familyFacts(form),
        ]}
      />
      {!form.erased && (
        <FormAnswersList
          {...{ unit, can }}
          id={form.id}
          read={(sensitive) => onlineApi.answers(unit, form.id, sensitive)}
        />
      )}
      {form.asked.length > 0 && !form.erased && (
        <section>
          <h3 className="mb-2 text-sm font-medium">{m.apply_photos()}</h3>
          <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3">
            {form.asked.map((document) => (
              <Photo
                key={document}
                name={paperName(document, form.ownPapers)}
                url={form.links.find((link) => link.document === document)?.url}
              />
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}

function Photo({ name, url }: { name: string; url: string | undefined }) {
  return (
    <li className="flex min-w-0 flex-col gap-1.5 text-sm">
      {url ? (
        <a
          href={url}
          target="_blank"
          rel="noreferrer"
          className="overflow-hidden rounded-lg border bg-subtle outline-none focus-visible:shadow-focus"
        >
          <img
            src={url}
            alt={m.online_photo_open({ document: name })}
            referrerPolicy="no-referrer"
            className="aspect-4/3 w-full object-cover"
          />
        </a>
      ) : (
        <span className="grid aspect-4/3 place-items-center rounded-lg border border-dashed text-faint-foreground">
          <ImageBrokenIcon aria-hidden className="size-6" />
        </span>
      )}
      <span className="font-medium">{name}</span>
      {!url && <span className="text-muted-foreground">{m.apply_photo_none()}</span>}
    </li>
  );
}

type AnswerProps = {
  unit: string;
  form: OnlineForm;
  onSaved: (form: OnlineForm) => void;
  onClose: () => void;
};

function TakeSheet({ unit, form, onSaved, onClose }: AnswerProps) {
  const [seen, setSeen] = useState<IntakeDocumentsItem[]>([]);
  return (
    <FormDialog
      title={m.online_take_title({ name: form.name })}
      description={m.online_take_about()}
      submit={m.online_take()}
      send={() => onlineApi.take(unit, form, seen)}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) =>
        form.asked.length > 0 && (
          <CheckList
            label={m.adm_documents_seen()}
            options={form.asked.map((key) => ({
              value: key,
              label: paperName(key, form.ownPapers),
            }))}
            value={seen}
            onChange={(next) => {
              changed();
              setSeen(form.asked.filter((key) => next.includes(key)));
            }}
          />
        )
      }
    </FormDialog>
  );
}

function AnswerSheet({
  unit,
  form,
  answer,
  onSaved,
  onClose,
}: AnswerProps & { answer: "sendBack" | "refuse" }) {
  const refusing = answer === "refuse";
  const { name } = form;
  return (
    <FormDialog
      title={refusing ? m.adm_decline_title({ name }) : m.online_send_back_title({ name })}
      description={refusing ? m.online_refuse_about() : m.online_send_back_about()}
      submit={refusing ? m.adm_decline() : m.online_send_back()}
      send={(_, data) => onlineApi[answer](unit, form, text(data, "reason"))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors) => (
        <Field
          label={refusing ? m.payout_reason() : m.online_to_correct()}
          hint={m.online_reason_hint()}
          error={errors.reason}
        >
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
