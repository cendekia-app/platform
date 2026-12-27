import {
  markIncidentNoticeSent,
  type IncidentNotice,
  type IncidentNoticeSendChannel,
} from "@cendekia/api-client/privacy";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";

import { CheckField } from "~/components/check-field";
import { EvidenceField } from "~/components/evidence-field";
import { FormDialog, text } from "~/components/form-dialog";
import { moment, MomentField } from "~/components/moment-field";
import { ChoiceField } from "~/components/record-fields";
import { readOptions } from "~/lib/console-api";
import { noticeChannels, noticeRecipients } from "~/lib/words";

const contents = {
  exposureCategories: { label: m.console_notice_data, hint: m.console_notice_data_hint },
  exposureTimingAndMethod: { label: m.console_notice_how, hint: m.console_notice_how_hint },
  mitigationAndRecovery: { label: m.console_notice_steps, hint: m.console_notice_steps_hint },
};
type Content = keyof typeof contents;

/** Only a public notice goes out publicly; it never stands in for telling a person or the authority. */
function channelsFor({ recipient }: IncidentNotice): Record<string, () => string> {
  const { public_notice, ...direct } = noticeChannels;
  return recipient === "public" ? { public_notice } : direct;
}

/** Records a notice that was already sent by hand; the console itself sends nothing. */
export function NoticeForm({ notice, onClose }: { notice: IncidentNotice; onClose: () => void }) {
  return (
    <FormDialog
      title={m.console_notice_record_for({ recipient: noticeRecipients[notice.recipient]() })}
      description={m.console_notice_record_hint()}
      onClose={onClose}
      send={(form) =>
        markIncidentNoticeSent(
          notice.id,
          {
            channel: text(form, "channel") as IncidentNoticeSendChannel,
            sentAt: moment(form, "sent"),
            complete: form.has("complete"),
            evidenceRef: text(form, "evidenceRef") ?? "",
            exposureCategories: text(form, "exposureCategories") ?? "",
            exposureTimingAndMethod: text(form, "exposureTimingAndMethod") ?? "",
            mitigationAndRecovery: text(form, "mitigationAndRecovery") ?? "",
          },
          readOptions,
        )
      }
    >
      {(errors) => (
        <>
          <ChoiceField
            label={m.console_notice_channel()}
            name="channel"
            words={channelsFor(notice)}
            error={errors.channel}
          />
          <MomentField label={m.console_notice_when()} name="sent" errors={errors} />
          {(Object.keys(contents) as Content[]).map((name) => (
            <Field
              key={name}
              label={contents[name].label()}
              hint={contents[name].hint()}
              error={errors[name]}
            >
              <Textarea name={name} required maxLength={2000} rows={3} />
            </Field>
          ))}
          <CheckField name="complete" label={m.console_notice_complete()} defaultChecked />
          <EvidenceField hint={m.console_notice_evidence_hint()} errors={errors} />
        </>
      )}
    </FormDialog>
  );
}
