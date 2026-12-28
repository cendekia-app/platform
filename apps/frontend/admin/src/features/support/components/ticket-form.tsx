import {
  createSupportTicket,
  type CreateSupportTicketRequestCategory,
  type CreateSupportTicketRequestChannel,
  type CreateSupportTicketRequestReporterRole,
} from "@cendekia/api-client/billing";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormDialog, text } from "~/components/form-dialog";
import { moment, MomentField } from "~/components/moment-field";
import { ChoiceField, FoundationField } from "~/components/record-fields";
import { writeOptions } from "~/lib/console-api";
import { enteredChannels, reporterRoles, ticketCategories } from "~/lib/words";

/** Records a contact from a school. Only the reporter's role is kept, never who they are (0002 UX-003). */
export function TicketForm({ foundation, onClose }: { foundation?: string; onClose: () => void }) {
  const [oldest] = useState(() => formatIsoDate(new Date(Date.now() - 6 * 86_400_000)));
  return (
    <FormDialog
      title={m.console_ticket_new()}
      description={m.console_ticket_privacy_note()}
      onClose={onClose}
      send={(form, key) =>
        createSupportTicket(
          {
            foundationId: foundation ?? text(form, "foundationId") ?? "",
            category: text(form, "category") as CreateSupportTicketRequestCategory,
            channel: text(form, "channel") as CreateSupportTicketRequestChannel,
            reporterRole: text(form, "reporterRole") as CreateSupportTicketRequestReporterRole,
            receivedAt: moment(form, "received"),
            summary: text(form, "summary") ?? "",
          },
          writeOptions(key),
        )
      }
    >
      {(errors) => (
        <>
          {!foundation && <FoundationField error={errors.foundationId} />}
          <ChoiceField
            label={m.console_ticket_category()}
            name="category"
            words={ticketCategories}
            error={errors.category}
          />
          <div className="grid items-start gap-4 sm:grid-cols-2">
            <ChoiceField
              label={m.console_ticket_channel()}
              name="channel"
              words={enteredChannels}
              error={errors.channel}
            />
            <ChoiceField
              label={m.console_ticket_reporter()}
              name="reporterRole"
              words={reporterRoles}
              error={errors.reporterRole}
            />
          </div>
          <MomentField
            label={m.console_ticket_received()}
            name="received"
            min={oldest}
            errors={errors}
          />
          <Field
            label={m.console_summary()}
            hint={m.console_ticket_summary_hint()}
            error={errors.summary}
          >
            <Textarea name="summary" required minLength={5} maxLength={500} rows={4} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
