import type { ClientReport } from "@cendekia/api-client/billing";
import { formatCalendarMonth, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { FormDialog, text } from "~/components/form-dialog";
import { MomentField, moment } from "~/components/moment-field";
import { ChoiceField } from "~/components/record-fields";
import { enteredChannels } from "~/lib/words";

import { makeReport, recordDelivery } from "./hooks/use-reports";

const notesOptions = {
  none: m.console_report_none,
  usage: m.console_report_usage_review,
  difference: m.console_report_difference_review,
  retry: m.console_report_drill_retry,
};
export const drills = {
  passed: m.console_report_passed,
  failed: m.console_report_failed,
  not_run: m.console_report_not_run,
};
const channels = {
  email: enteredChannels.email,
  whatsapp: enteredChannels.whatsapp,
  in_person: enteredChannels.in_person,
};

export function MakeReport({
  foundationId,
  onClose,
  onCreated,
}: {
  foundationId: string;
  onClose: () => void;
  onCreated: (id: string) => void;
}) {
  const [last] = useState(() => {
    const day = new Date(formatIsoDate(new Date()));
    day.setUTCDate(0);
    return formatIsoDate(day).slice(0, 7);
  });
  return (
    <FormDialog
      title={m.console_report_new()}
      description={m.console_report_hint()}
      submit={m.console_report_new()}
      saved={m.console_report_created()}
      onClose={onClose}
      confirm={(form) =>
        m.console_report_make_confirm({ month: formatCalendarMonth(text(form, "month") ?? last) })
      }
      send={async (form, key) => {
        const choice = text(form, "notes") as keyof typeof notesOptions;
        const notes = choice === "none" ? undefined : notesOptions[choice]();
        const report = await makeReport(
          {
            foundationId,
            month: text(form, "month") ?? last,
            availability: Math.round(Number(text(form, "availability")?.replace(",", ".")) * 100),
            backupDaysSucceeded: Number(text(form, "days")),
            restoreDrillOutcome: text(form, "drill") as keyof typeof drills,
            ...(notes ? { notes } : {}),
          },
          key,
        );
        onCreated(report.id);
      }}
    >
      {(errors) => (
        <>
          <Field label={m.console_usage_month()} error={errors.month}>
            <Input type="month" name="month" required defaultValue={last} max={last} />
          </Field>
          <Field
            label={m.console_report_availability()}
            error={errors.availability}
            hint={m.console_report_units()}
          >
            <Input
              name="availability"
              inputMode="decimal"
              required
              pattern="(100([,.]00?)?|[0-9]{1,2}([,.][0-9]{1,2})?)"
            />
          </Field>
          <Field label={m.console_report_backup()} error={errors.days}>
            <Input name="days" inputMode="numeric" required pattern="[0-9]|[12][0-9]|3[01]" />
          </Field>
          <ChoiceField
            name="drill"
            label={m.console_report_drill()}
            words={drills}
            error={errors.drill}
          />
          <ChoiceField
            name="notes"
            label={m.console_report_notes()}
            words={notesOptions}
            defaultValue="none"
            error={errors.notes}
          />
        </>
      )}
    </FormDialog>
  );
}

export function RecordDelivery({ report, onClose }: { report: ClientReport; onClose: () => void }) {
  return (
    <FormDialog
      title={m.console_report_sent()}
      description={m.console_report_sent_hint()}
      submit={m.console_report_sent()}
      saved={m.console_report_recorded()}
      onClose={onClose}
      confirm={() => m.console_report_confirm()}
      send={(form) => {
        const time = moment(form, "sent");
        // MomentField records whole minutes. A delivery in the creation minute cannot precede creation.
        const elapsed = Date.parse(report.createdAt) - Date.parse(time);
        const sentAt = elapsed > 0 && elapsed < 60000 ? report.createdAt : time;
        return recordDelivery(report, {
          sentAt,
          sentChannel: text(form, "channel") as keyof typeof channels,
        });
      }}
    >
      {(errors) => (
        <>
          <ChoiceField
            name="channel"
            label={m.console_report_channel()}
            words={channels}
            error={errors.channel}
          />
          <MomentField
            name="sent"
            label={m.console_report_when()}
            min={formatIsoDate(new Date(report.createdAt))}
            errors={errors}
          />
        </>
      )}
    </FormDialog>
  );
}
