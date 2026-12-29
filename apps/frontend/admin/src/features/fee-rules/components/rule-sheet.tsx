import { decideFeeAuthority, type FeeAuthority, type UnitSummary } from "@cendekia/api-client/org";
import {
  decideFeeAuthorityBodyNoteMax,
  decideFeeAuthorityBodyNoteMin,
} from "@cendekia/contracts/org";
import { formatCalendarDay } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { DetailSheet, Section } from "~/components/detail-sheet";
import { FormDialog, text } from "~/components/form-dialog";
import { matchOptions } from "~/lib/console-api";

import { feeKinds, sortRules, standing } from "../model";
import { RuleForm } from "./rule-form";

type Decision = "approve" | "reject" | "revoke";
const steps: Record<Decision, { title: () => string; hint: () => string }> = {
  approve: { title: m.console_fee_rule_approve, hint: m.console_fee_rule_approve_hint },
  reject: { title: m.console_fee_rule_reject, hint: m.console_fee_rule_reject_hint },
  revoke: { title: m.console_fee_rule_stop, hint: m.console_fee_rule_stop_hint },
};

/** One school's fee rule: what applies now, and the next one waiting for a second member of staff. */
export function RuleSheet({
  unit,
  rules,
  today,
  onClose,
}: {
  unit: UnitSummary;
  rules: FeeAuthority[];
  today: string;
  onClose: () => void;
}) {
  const [step, setStep] = useState<Decision | "new">();
  const { waiting, latest, current, past } = sortRules(rules);
  const state = standing(latest, today);
  const close = () => setStep(undefined);
  const target = step === "revoke" ? current : waiting;
  return (
    <DetailSheet
      title={unit.name}
      status={<Badge tone={state.tone}>{state.label}</Badge>}
      onClose={onClose}
      actions={
        waiting && !waiting.proposedByMe ? (
          <>
            <Button variant="ghost" onClick={() => setStep("reject")}>
              {m.console_fee_rule_reject()}
            </Button>
            <Button variant="primary" onClick={() => setStep("approve")}>
              {m.console_fee_rule_approve()}
            </Button>
          </>
        ) : (
          !waiting && (
            <Button variant="primary" onClick={() => setStep("new")}>
              {m.console_fee_rule_new()}
            </Button>
          )
        )
      }
    >
      {waiting && (
        <Section title={m.console_fee_rule_waiting()}>
          {waiting.proposedByMe && <Notice title={m.console_fee_rule_other()} />}
          <Rule rule={waiting} />
        </Section>
      )}
      {latest ? (
        <Section
          title={m.console_fee_rule_now()}
          action={
            current && (
              <Button size="sm" variant="ghost" onClick={() => setStep("revoke")}>
                {m.console_fee_rule_stop()}
              </Button>
            )
          }
        >
          <Rule rule={latest} />
        </Section>
      ) : (
        !waiting && (
          <p className="text-sm text-muted-foreground">{m.console_fee_rule_none_next()}</p>
        )
      )}
      {past.length > 0 && (
        <Section title={m.console_fee_rule_past()}>
          <ul className="divide-y rounded-lg border text-sm">
            {past.map((rule) => (
              <PastRule key={rule.id} rule={rule} today={today} />
            ))}
          </ul>
        </Section>
      )}
      {step === "new" && <RuleForm unit={unit} last={latest} onClose={close} />}
      {step && step !== "new" && target && (
        <FormDialog
          title={steps[step].title()}
          description={steps[step].hint()}
          submit={steps[step].title()}
          onClose={close}
          send={(form) =>
            decideFeeAuthority(
              unit.id,
              target.id,
              { decision: step, note: text(form, "note") ?? "" },
              matchOptions(target.version),
            )
          }
        >
          {(errors) => (
            <Field label={m.console_fee_rule_note()} error={errors.note}>
              <Textarea
                name="note"
                required
                rows={3}
                minLength={decideFeeAuthorityBodyNoteMin}
                maxLength={decideFeeAuthorityBodyNoteMax}
              />
            </Field>
          )}
        </FormDialog>
      )}
    </DetailSheet>
  );
}

function PastRule({ rule, today }: { rule: FeeAuthority; today: string }) {
  const { label, tone } = standing(rule, today);
  return (
    <li className="flex items-center gap-3 px-3 py-2.5">
      <span className="grid min-w-0 flex-1">
        <span className="truncate font-medium">{rule.decreeNumber}</span>
        <span className="text-xs text-muted-foreground">
          {m.console_fee_rule_range({
            from: formatCalendarDay(rule.validFrom),
            through: formatCalendarDay(rule.validThrough),
          })}
        </span>
      </span>
      <Badge tone={rule.status === "approved" ? "neutral" : tone}>
        {rule.status === "approved" ? m.console_fee_rule_replaced() : label}
      </Badge>
    </li>
  );
}

const yes = (on: boolean) => (on ? m.console_yes() : m.console_no());

function Rule({ rule }: { rule: FeeAuthority }) {
  return (
    <FactGrid
      className="@lg:grid-cols-1"
      items={[
        {
          label: m.console_fee_rule_kinds(),
          value: rule.allowedFeeKinds.map((kind) => feeKinds[kind]()).join(", ") || "–",
        },
        { label: m.console_fee_rule_voluntary(), value: yes(rule.acceptVoluntary) },
        { label: m.console_fee_rule_relief(), value: yes(rule.reliefApproved) },
        { label: m.console_fee_rule_custody(), value: yes(rule.custodyApproved) },
        { label: m.console_fee_rule_opening(), value: yes(rule.openingApproved) },
        {
          label: m.console_fee_rule_valid(),
          value: m.console_fee_rule_range({
            from: formatCalendarDay(rule.validFrom),
            through: formatCalendarDay(rule.validThrough),
          }),
        },
        {
          label: m.console_fee_rule_decree(),
          value: `${rule.decreeNumber}, ${formatCalendarDay(rule.decreedOn)}`,
        },
        { label: m.console_fee_rule_issuer(), value: rule.issuer },
        { label: m.console_fee_rule_office(), value: rule.jurisdiction },
        ...(rule.note ? [{ label: m.console_fee_rule_note(), value: rule.note }] : []),
      ]}
    />
  );
}
