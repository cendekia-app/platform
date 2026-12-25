import {
  createIncidentNotice,
  updateIncident,
  type Incident,
  type IncidentNotice,
  type IncidentUpdateSeverity,
  type IncidentUpdateStatus,
} from "@cendekia/api-client/privacy";
import { formatDateTime, formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { useState } from "react";

import { CheckField } from "~/components/check-field";
import { ConfirmAction } from "~/components/confirm-action";
import { DetailSheet, Section } from "~/components/detail-sheet";
import { FormDialog, text } from "~/components/form-dialog";
import { moment, MomentField } from "~/components/moment-field";
import { ChoiceField } from "~/components/record-fields";
import { matchOptions, writeOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { incidentStates, labels, noticeRecipients, severities } from "~/lib/words";

import { AffectedField } from "./incident-form";
import { NoticeForm } from "./notice-form";

type Step = "edit" | "contained" | "closed" | "public";

/** One incident: what happened, who has to be told and by when, and the step that moves it on. */
export function IncidentSheet({ incident, onClose }: { incident: Incident; onClose: () => void }) {
  const [step, setStep] = useState<Step>();
  const [notice, setNotice] = useState<IncidentNotice>();
  const [publicKey] = useState(() => crypto.randomUUID());
  const { nameOf } = useDirectory();
  const at = (value?: string) => (value ? formatDateTime(new Date(value)) : m.console_not_yet());
  const close = () => setStep(undefined);
  const next = { open: "contained", contained: "closed", closed: undefined } as const;
  const to = next[incident.status];
  const move = (status: IncidentUpdateStatus) =>
    updateIncident(incident.id, { status }, matchOptions(incident.version));
  return (
    <DetailSheet
      title={m.console_incident()}
      status={
        <>
          <Badge tone={severities[incident.severity].tone}>
            {severities[incident.severity].label()}
          </Badge>
          <Badge tone={incidentStates[incident.status].tone}>
            {incidentStates[incident.status].label()}
          </Badge>
        </>
      }
      onClose={onClose}
      actions={
        to && (
          <>
            <Button onClick={() => setStep("edit")}>{m.console_edit()}</Button>
            <Button variant="primary" onClick={() => setStep(to)}>
              {to === "closed" ? m.console_incident_close() : m.console_incident_contain()}
            </Button>
          </>
        )
      }
    >
      <Section title={m.console_summary()}>
        <p className="text-sm wrap-anywhere whitespace-pre-wrap">{incident.summary}</p>
      </Section>
      <FactGrid
        className="@lg:grid-cols-1"
        items={[
          { label: m.console_foundation(), value: nameOf(incident.foundationId) },
          { label: m.console_unit(), value: incident.unitIds.map(nameOf).join(", ") },
          { label: m.console_incident_detected(), value: at(incident.detectedAt) },
          { label: m.console_incident_aware(), value: at(incident.processorAwareAt) },
          { label: m.console_incident_controller(), value: at(incident.controllerAwareAt) },
          ...(incident.affectedSubjectCount === undefined
            ? []
            : [
                {
                  label: m.console_incident_affected(),
                  value: formatNumber(incident.affectedSubjectCount),
                },
              ]),
        ]}
      />
      <Section
        title={m.console_incident_notices()}
        action={
          to &&
          incident.controllerAwareAt &&
          !incident.notices.some((item) => item.recipient === "public") && (
            <Button size="sm" onClick={() => setStep("public")}>
              {m.console_notice_add_public()}
            </Button>
          )
        }
      >
        <ul className="divide-y text-sm">
          {incident.notices.map((item) => (
            <NoticeRow key={item.id} notice={item} onSend={() => setNotice(item)} />
          ))}
        </ul>
      </Section>
      {notice && <NoticeForm notice={notice} onClose={() => setNotice(undefined)} />}
      {step === "edit" && <EditIncident incident={incident} onClose={close} />}
      {step === "public" && (
        <ConfirmAction
          title={m.console_notice_add_public()}
          description={m.console_notice_public_body()}
          confirm={m.console_notice_add()}
          tone="primary"
          send={() =>
            createIncidentNotice(incident.id, { recipient: "public" }, writeOptions(publicKey))
          }
          onClose={close}
        />
      )}
      {(step === "contained" || step === "closed") && (
        <ConfirmAction
          title={
            step === "closed"
              ? m.console_incident_close_title()
              : m.console_incident_contain_title()
          }
          description={
            step === "closed" ? m.console_incident_close_body() : m.console_incident_contain_body()
          }
          confirm={step === "closed" ? m.console_incident_close() : m.console_incident_contain()}
          tone="primary"
          send={() => move(step)}
          onClose={close}
        />
      )}
    </DetailSheet>
  );
}

function NoticeRow({ notice, onSend }: { notice: IncidentNotice; onSend: () => void }) {
  const [now] = useState(() => new Date().toISOString());
  const sent = notice.status === "sent";
  const late = !sent && notice.dueAt < now;
  return (
    <li className="flex flex-wrap items-center gap-3 py-2.5">
      <span className="grid min-w-0 flex-1 basis-40">
        <span className="truncate font-medium">{noticeRecipients[notice.recipient]()}</span>
        <span className="text-xs text-muted-foreground tabular">
          {sent && notice.sentAt
            ? m.console_notice_sent_at({ time: formatDateTime(new Date(notice.sentAt)) })
            : m.console_notice_due({ time: formatDateTime(new Date(notice.dueAt)) })}
        </span>
      </span>
      <Badge tone={sent ? "success" : late ? "danger" : "warning"}>
        {sent
          ? m.console_notice_sent()
          : late
            ? m.console_notice_late()
            : notice.status === "partial"
              ? m.console_notice_partial()
              : m.console_notice_pending()}
      </Badge>
      {!sent && (
        <Button size="sm" onClick={onSend}>
          {m.console_notice_record()}
        </Button>
      )}
    </li>
  );
}

function EditIncident({ incident, onClose }: { incident: Incident; onClose: () => void }) {
  const [controller, setController] = useState(false);
  return (
    <FormDialog
      title={m.console_incident_edit()}
      onClose={onClose}
      send={(form) => {
        const count = text(form, "affected");
        return updateIncident(
          incident.id,
          {
            severity: text(form, "severity") as IncidentUpdateSeverity,
            affectedSubjectCount: count === undefined ? undefined : Number(count),
            controllerAwareAt: controller ? moment(form, "controller") : undefined,
          },
          matchOptions(incident.version),
        );
      }}
    >
      {(errors) => (
        <>
          <ChoiceField
            label={m.console_severity()}
            name="severity"
            words={labels(severities)}
            defaultValue={incident.severity}
            error={errors.severity}
          />
          <AffectedField error={errors.affected} value={incident.affectedSubjectCount} />
          {!incident.controllerAwareAt && (
            <CheckField
              name="controllerAware"
              label={m.console_incident_controller_told()}
              checked={controller}
              onCheckedChange={setController}
            />
          )}
          {controller && (
            <MomentField
              label={m.console_incident_controller()}
              name="controller"
              min={formatIsoDate(new Date(incident.detectedAt))}
              errors={errors}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}
