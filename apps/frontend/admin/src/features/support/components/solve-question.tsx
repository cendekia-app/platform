import { ApiError } from "@cendekia/api-client";
import {
  getSupportTicket,
  resolveSupportTicket,
  type SupportTicket,
} from "@cendekia/api-client/billing";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { FormDialog, text } from "~/components/form-dialog";
import { matchOptions, ok, readOptions, Refusal } from "~/lib/console-api";

import { messagesQuery } from "./question-talk";

/**
 * Solves a question with a last message the school reads. It holds the version of the ticket the agent opened this on, so
 * a message written meanwhile is refused by the server and then shown here, with the agent's own text still in the field.
 */
export function SolveQuestion({ ticket, onClose }: { ticket: SupportTicket; onClose: () => void }) {
  const client = useQueryClient();
  const [version, setVersion] = useState(ticket.version);
  const messages = useQuery(messagesQuery(ticket.id));
  const newest = messages.data?.items.findLast(({ fromSchool }) => fromSchool);
  return (
    <FormDialog
      title={m.console_ticket_resolve()}
      submit={m.console_ticket_resolve()}
      description={m.console_ticket_privacy_note()}
      onClose={onClose}
      send={async (form) => {
        try {
          await resolveSupportTicket(
            ticket.id,
            { resolution: text(form, "resolution") ?? "" },
            matchOptions(version),
          );
        } catch (error) {
          if (!(error instanceof ApiError) || error.status !== 412) throw error;
          const now = await ok(getSupportTicket(ticket.id, readOptions));
          // An earlier try whose answer was lost, or a colleague, has solved it.
          if (now.status === "resolved") return;
          await messages.refetch();
          setVersion(now.version);
          void client.invalidateQueries({ queryKey: ["tickets"] });
          throw new Refusal(m.console_question_newer());
        }
      }}
    >
      {(errors) => (
        <>
          {newest && (
            <div className="flex flex-col gap-1.5 text-sm">
              <p className="font-medium">{m.console_question_newest()}</p>
              <p className="rounded-lg bg-subtle p-3 wrap-anywhere whitespace-pre-line">
                {newest.text}
              </p>
            </div>
          )}
          <Field
            label={m.console_question_last()}
            hint={m.console_question_last_hint()}
            error={errors.resolution}
          >
            <Textarea name="resolution" required minLength={5} maxLength={500} rows={4} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
