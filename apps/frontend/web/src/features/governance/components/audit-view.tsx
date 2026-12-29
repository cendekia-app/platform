import type { AuditFinding, FoundationAudit } from "@cendekia/api-client/consolidation";
import { formatShortDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, PageHeader } from "@cendekia/ui/components/page";
import { CaretLeftIcon } from "@phosphor-icons/react";

import { Facts } from "~/components/display/fact-list";

import { auditMark, findingMark, openFindings, weights } from "../model/audit";
import type { Governed, Viewer } from "../model/reader";
import type { AuditCan, AuditStep } from "./audit-dialogs";

/** One audit: what is checked, then each finding with what the school did about it. */
export function AuditView({
  audit,
  data: { viewer, today },
  can,
  onStep,
  onBack,
}: {
  audit: FoundationAudit;
  data: Governed<FoundationAudit>;
  can: AuditCan;
  onStep: (step: AuditStep) => void;
  onBack: () => void;
}) {
  const mark = auditMark(audit, today);
  const writes = viewer === "office" && can.write && !audit.closedOn;
  return (
    <>
      <Block>
        <Button variant="ghost" size="sm" className="-ml-2" onClick={onBack}>
          <CaretLeftIcon aria-hidden />
          {m.gov_audits_all()}
        </Button>
      </Block>
      <PageHeader
        title={audit.subject}
        meta={[
          <Badge key="state" tone={mark.tone}>
            {mark.text}
          </Badge>,
        ]}
        actions={
          writes && (
            <>
              <Button onClick={() => onStep({ kind: "change", audit })}>{m.gov_change()}</Button>
              {audit.findings.length > 0 && openFindings(audit).length === 0 ? (
                <>
                  <Button onClick={() => onStep({ kind: "find", audit })}>
                    {m.gov_finding_add()}
                  </Button>
                  <Button variant="primary" onClick={() => onStep({ kind: "close", audit })}>
                    {m.gov_audit_close()}
                  </Button>
                </>
              ) : (
                <>
                  {!audit.findings.length && (
                    <Button onClick={() => onStep({ kind: "close", audit })}>
                      {m.gov_audit_close()}
                    </Button>
                  )}
                  <Button variant="primary" onClick={() => onStep({ kind: "find", audit })}>
                    {m.gov_finding_add()}
                  </Button>
                </>
              )}
            </>
          )
        }
      />
      <div className="grid items-start gap-3 @4xl:grid-cols-[minmax(0,1fr)_20rem]">
        <Block className="flex min-w-0 flex-col gap-3 @4xl:order-first">
          {audit.findings.length === 0 && (
            <Card>
              <EmptyState
                title={m.gov_findings_none()}
                description={writes ? m.gov_findings_none_office() : undefined}
              />
            </Card>
          )}
          {audit.findings.map((finding) => (
            <FindingCard
              key={finding.id}
              {...{ finding, viewer }}
              can={{ write: writes, answer: viewer === "school" && can.answer }}
              onStep={(kind) => onStep({ kind, finding, audit })}
            />
          ))}
        </Block>
        <Block className="order-first @4xl:order-none">
          <Card>
            <CardHeader title={m.gov_audit_about()} />
            <Facts
              className="px-5 pb-3"
              items={[
                ...(viewer === "school"
                  ? []
                  : [{ label: m.gov_school(), value: audit.schoolName }]),
                { label: m.gov_audit_lead(), value: audit.lead },
                {
                  label: m.gov_audit_period(),
                  value: m.gov_span({
                    from: formatShortDate(audit.checkedFrom),
                    to: formatShortDate(audit.checkedTo),
                  }),
                },
                {
                  label: m.gov_audit_days(),
                  value: m.gov_span({
                    from: formatShortDate(audit.startsOn),
                    to: formatShortDate(audit.endsOn),
                  }),
                },
                ...(audit.closedOn
                  ? [{ label: m.gov_audit_closed_on(), value: formatShortDate(audit.closedOn) }]
                  : []),
              ]}
            />
            {audit.conclusion && (
              <div className="border-t px-5 py-4">
                <Told label={m.gov_audit_conclusion()} text={audit.conclusion} />
              </div>
            )}
          </Card>
        </Block>
      </div>
    </>
  );
}

function Told({ label, text }: { label: string; text: string }) {
  return (
    <div className="min-w-0">
      <p className="text-sm text-muted-foreground">{label}</p>
      <p className="mt-0.5 text-sm leading-relaxed wrap-anywhere whitespace-pre-line">{text}</p>
    </div>
  );
}

type FindingKind = Extract<AuditStep, { finding: AuditFinding }>["kind"];

function FindingCard({
  finding,
  viewer,
  can,
  onStep,
}: {
  finding: AuditFinding;
  viewer: Viewer;
  can: AuditCan;
  onStep: (kind: FindingKind) => void;
}) {
  const mark = findingMark(finding, viewer);
  const actions = actionsOf(finding, can);
  const parts = [
    { label: m.gov_finding_condition(), text: finding.condition },
    { label: m.gov_finding_criterion(), text: finding.criterion },
    { label: m.gov_finding_cause(), text: finding.cause },
    { label: m.gov_finding_effect(), text: finding.effect },
    { label: m.gov_finding_fix(), text: finding.recommendation },
  ].filter(({ text }) => text);
  return (
    <Card>
      <div className="flex flex-col gap-4 p-5">
        <div>
          <h2 className="text-md font-semibold wrap-anywhere">{finding.title}</h2>
          <div className="mt-2 flex flex-wrap items-center gap-1.5">
            <Badge tone={mark.tone}>{mark.text}</Badge>
            <Badge>{weights[finding.weight]()}</Badge>
            <Badge>{m.gov_finding_due({ day: formatShortDate(finding.dueOn) })}</Badge>
          </div>
        </div>
        {parts.map((part) => (
          <Told key={part.label} {...part} />
        ))}
        {(finding.answer || finding.reason) && (
          <div className="flex flex-col gap-3 rounded-lg bg-subtle p-4">
            {finding.answer && finding.answeredOn && (
              <Told
                label={m.gov_finding_answered({ day: formatShortDate(finding.answeredOn) })}
                text={finding.answer}
              />
            )}
            {finding.reason && (
              <Told
                label={
                  finding.state === "withdrawn" ? m.gov_finding_why() : m.gov_finding_returned()
                }
                text={finding.reason}
              />
            )}
          </div>
        )}
      </div>
      {actions.length > 0 && (
        <CardFooter>
          <div className="flex flex-wrap justify-end gap-2 max-sm:w-full max-sm:*:flex-1 sm:ml-auto">
            {actions.map(({ kind, label, primary }) => (
              <Button
                key={kind}
                variant={primary ? "primary" : undefined}
                onClick={() => onStep(kind)}
              >
                {label()}
              </Button>
            ))}
          </div>
        </CardFooter>
      )}
    </Card>
  );
}

/** What the reader may do with a finding now; the server keeps the same rule. */
function actionsOf(
  { state }: Pick<AuditFinding, "state">,
  can: AuditCan,
): { kind: FindingKind; label: () => string; primary?: boolean }[] {
  if (can.answer && state === "sent")
    return [{ kind: "answer", label: m.gov_finding_answer_act, primary: true }];
  if (!can.write) return [];
  switch (state) {
    case "draft":
      return [
        { kind: "withdraw", label: m.gov_finding_withdraw },
        { kind: "edit", label: m.gov_change },
        { kind: "send", label: m.gov_finding_send, primary: true },
      ];
    case "sent":
      return [{ kind: "withdraw", label: m.gov_finding_withdraw }];
    case "answered":
      return [
        { kind: "return", label: m.gov_finding_return },
        { kind: "accept", label: m.gov_finding_accept, primary: true },
      ];
    default:
      return [];
  }
}
