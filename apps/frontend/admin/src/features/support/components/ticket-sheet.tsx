import {
  getSupportTicket,
  reopenSupportTicket,
  resolveSupportTicket,
  respondSupportTicket,
  updateSupportTicket,
  type SupportTicket,
  type UpdateSupportTicketRequestCategory,
} from "@cendekia/api-client/billing";
import { formatDateTime, formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { ConfirmAction } from "~/components/confirm-action";
import { DetailSheet, Section } from "~/components/detail-sheet";
import { FormDialog, text } from "~/components/form-dialog";
import { moment, MomentField } from "~/components/moment-field";
import { ChoiceField } from "~/components/record-fields";
import { matchOptions, ok, readOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { reporterRoles, ticketCategories, ticketChannels, ticketStates } from "~/lib/words";

import { QuestionTalk } from "./question-talk";
import { SolveQuestion } from "./solve-question";

type Step = "edit" | "respond" | "resolve" | "reopen";

const at = (value?: string) => (value ? formatDateTime(new Date(value)) : m.console_not_yet());

/** A ticket from the first message to its solution, with the next step as the main button. */
export function TicketSheet({
  ticket: listed,
  onClose,
}: {
  ticket: SupportTicket;
  onClose: () => void;
}) {
  // Read on its own, so it stays right when the list is filtered by a state it has left.
  const { data: ticket } = useQuery({
    queryKey: ["tickets", "one", listed.id],
    queryFn: () => ok(getSupportTicket(listed.id, readOptions)),
    initialData: listed,
    staleTime: 0,
    refetchInterval: listed.channel === "app" ? 30_000 : false,
  });
  const asked = ticket.channel === "app";
  const [step, setStep] = useState<Step>();
  const { nameOf } = useDirectory();
  const close = () => setStep(undefined);
  return (
    <DetailSheet
      title={ticketCategories[ticket.category]()}
      status={
        <Badge tone={ticketStates[ticket.status].tone}>{ticketStates[ticket.status].label()}</Badge>
      }
      onClose={onClose}
      actions={
        ticket.status === "resolved" ? (
          <Button onClick={() => setStep("reopen")}>{m.console_ticket_reopen()}</Button>
        ) : (
          <>
            <Button variant="ghost" onClick={() => setStep("edit")}>
              {m.console_edit()}
            </Button>
            {ticket.status === "open" && !asked && (
              <Button onClick={() => setStep("respond")}>{m.console_ticket_respond()}</Button>
            )}
            <Button variant="primary" onClick={() => setStep("resolve")}>
              {m.console_ticket_resolve()}
            </Button>
          </>
        )
      }
    >
      <Section title={m.console_summary()}>
        <p className="text-sm wrap-anywhere whitespace-pre-wrap">{ticket.summary}</p>
      </Section>
      <FactGrid
        className="@lg:grid-cols-1"
        items={[
          { label: m.console_foundation(), value: nameOf(ticket.foundationId) },
          ...(ticket.unitId ? [{ label: m.console_unit(), value: nameOf(ticket.unitId) }] : []),
          { label: m.console_ticket_channel(), value: ticketChannels[ticket.channel]() },
          ...(ticket.page ? [{ label: m.console_question_page(), value: ticket.page }] : []),
          { label: m.console_ticket_reporter(), value: reporterRoles[ticket.reporterRole]() },
          { label: m.console_ticket_received(), value: at(ticket.receivedAt) },
          { label: m.console_ticket_responded_at(), value: at(ticket.respondedAt) },
          ...(ticket.firstResponseWorkingMinutes === undefined
            ? []
            : [
                {
                  label: m.console_ticket_wait(),
                  value: workingTime(ticket.firstResponseWorkingMinutes),
                },
              ]),
          { label: m.console_ticket_resolved_at(), value: at(ticket.resolvedAt) },
        ]}
      />
      {asked && <QuestionTalk ticket={ticket} />}
      {step === "edit" && <EditTicket ticket={ticket} onClose={close} />}
      {step === "respond" && <RespondTicket ticket={ticket} onClose={close} />}
      {step === "resolve" &&
        (asked ? (
          <SolveQuestion ticket={ticket} onClose={close} />
        ) : (
          <ResolveTicket ticket={ticket} onClose={close} />
        ))}
      {step === "reopen" && (
        <ConfirmAction
          title={m.console_ticket_reopen_title()}
          description={m.console_ticket_reopen_body()}
          confirm={m.console_ticket_reopen()}
          tone="primary"
          send={() => reopenSupportTicket(ticket.id, matchOptions(ticket.version))}
          onClose={close}
        />
      )}
    </DetailSheet>
  );
}

/** "2 jam 15 menit" of working time; schools are promised an answer in working hours. */
function workingTime(minutes: number) {
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  if (!hours) return m.console_minutes({ minutes: formatNumber(rest) });
  if (!rest) return m.console_hours({ hours: formatNumber(hours) });
  return m.console_hours_minutes({ hours: formatNumber(hours), minutes: formatNumber(rest) });
}

type StepProps = { ticket: SupportTicket; onClose: () => void };

function EditTicket({ ticket, onClose }: StepProps) {
  return (
    <FormDialog
      title={m.console_ticket_edit()}
      description={m.console_ticket_privacy_note()}
      onClose={onClose}
      send={(form) =>
        updateSupportTicket(
          ticket.id,
          {
            category: text(form, "category") as UpdateSupportTicketRequestCategory,
            summary: text(form, "summary"),
          },
          matchOptions(ticket.version),
        )
      }
    >
      {(errors) => (
        <>
          <ChoiceField
            label={m.console_ticket_category()}
            name="category"
            words={ticketCategories}
            defaultValue={ticket.category}
            error={errors.category}
          />
          <Field
            label={m.console_summary()}
            hint={m.console_ticket_summary_hint()}
            error={errors.summary}
          >
            <Textarea
              name="summary"
              required
              minLength={5}
              maxLength={500}
              rows={4}
              defaultValue={ticket.summary}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}

function RespondTicket({ ticket, onClose }: StepProps) {
  return (
    <FormDialog
      title={m.console_ticket_respond()}
      description={m.console_ticket_respond_hint()}
      onClose={onClose}
      send={(form) =>
        respondSupportTicket(
          ticket.id,
          { respondedAt: moment(form, "responded") },
          matchOptions(ticket.version),
        )
      }
    >
      {(errors) => (
        <MomentField
          label={m.console_ticket_responded_at()}
          name="responded"
          min={formatIsoDate(new Date(ticket.receivedAt))}
          errors={errors}
        />
      )}
    </FormDialog>
  );
}

function ResolveTicket({ ticket, onClose }: StepProps) {
  return (
    <FormDialog
      title={m.console_ticket_resolve()}
      description={m.console_ticket_privacy_note()}
      onClose={onClose}
      send={(form) =>
        resolveSupportTicket(
          ticket.id,
          { resolution: text(form, "resolution") ?? "" },
          matchOptions(ticket.version),
        )
      }
    >
      {(errors) => (
        <Field
          label={m.console_ticket_resolution()}
          hint={m.console_ticket_resolution_hint()}
          error={errors.resolution}
        >
          <Textarea name="resolution" required minLength={5} maxLength={500} rows={4} />
        </Field>
      )}
    </FormDialog>
  );
}
