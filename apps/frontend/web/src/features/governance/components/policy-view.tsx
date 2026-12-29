import type { FoundationPolicy } from "@cendekia/api-client/consolidation";
import { formatShortDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";

import { Facts } from "~/components/display/fact-list";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

import { governanceApi } from "../hooks/governance-api";
import { policyMark, toConfirm } from "../model/policy";
import type { Viewer } from "../model/reader";
import type { PolicyCan } from "./policy-dialogs";

type OnStep = (kind: "change" | "issue" | "withdraw") => void;

/** The text of a policy, with the one thing the reader may do about it. */
export function PolicyView({
  policy,
  viewer,
  unit,
  can,
  onStep,
  onDone,
  onClose,
}: {
  policy: FoundationPolicy;
  viewer: Viewer;
  unit: string | undefined;
  can: PolicyCan;
  onStep: OnStep;
  onDone: (message: string) => void;
  onClose: () => void;
}) {
  const mark = policyMark(policy, viewer);
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent size="lg" aria-describedby={undefined}>
        <DialogHeader>
          <DialogTitle className="wrap-anywhere">{policy.title}</DialogTitle>
        </DialogHeader>
        <DialogBody className="flex flex-col gap-5">
          <Facts
            className="rounded-lg bg-subtle px-4"
            items={[
              { label: m.gov_state(), value: <Badge tone={mark.tone}>{mark.text}</Badge> },
              ...(policy.number ? [{ label: m.gov_policy_number(), value: policy.number }] : []),
              { label: m.gov_policy_starts(), value: formatShortDate(policy.startsOn) },
              ...(policy.reason
                ? [{ label: m.gov_policy_why_withdrawn(), value: policy.reason }]
                : []),
            ]}
          />
          <p className="text-base leading-relaxed wrap-anywhere whitespace-pre-line">
            {policy.body}
          </p>
          {viewer !== "school" && policy.receipts.length > 0 && (
            <Readers receipts={policy.receipts} />
          )}
        </DialogBody>
        {viewer === "office" && policy.state !== "withdrawn" && (can.write || can.issue) && (
          <OfficeSteps {...{ can, onStep }} draft={policy.state === "draft"} />
        )}
        {unit && viewer === "school" && can.confirm && toConfirm(policy) && (
          <Confirm {...{ unit, policy }} onDone={() => onDone(m.gov_policy_confirmed())} />
        )}
      </DialogContent>
    </Dialog>
  );
}

function Readers({ receipts }: Pick<FoundationPolicy, "receipts">) {
  return (
    <section>
      <h3 className="text-sm font-semibold">{m.gov_policy_for()}</h3>
      <Facts
        items={receipts.map(({ school, confirmedOn }) => ({
          label: school.name,
          value: confirmedOn
            ? m.gov_read_on({ day: formatShortDate(confirmedOn) })
            : m.gov_not_read(),
        }))}
      />
    </section>
  );
}

function OfficeSteps({ draft, can, onStep }: { draft: boolean; can: PolicyCan; onStep: OnStep }) {
  return (
    <DialogFooter>
      {can.issue && (
        <Button onClick={() => onStep("withdraw")}>
          {draft ? m.gov_policy_drop() : m.gov_policy_withdraw()}
        </Button>
      )}
      {draft && can.write && (
        <Button className="sm:ml-auto" onClick={() => onStep("change")}>
          {m.gov_change()}
        </Button>
      )}
      {draft && can.issue && (
        <Button variant="primary" onClick={() => onStep("issue")}>
          {m.gov_policy_issue()}
        </Button>
      )}
    </DialogFooter>
  );
}

function Confirm({
  unit,
  policy,
  onDone,
}: {
  unit: string;
  policy: FoundationPolicy;
  onDone: () => void;
}) {
  const command = useCommand<void, FoundationPolicy>({
    send: () => governanceApi.confirmPolicy(unit, policy),
    done: onDone,
  });
  return (
    <DialogFooter>
      <Failure text={command.failure} />
      <Button variant="primary" loading={command.busy} onClick={() => command.run()}>
        {m.gov_policy_confirm()}
      </Button>
    </DialogFooter>
  );
}
