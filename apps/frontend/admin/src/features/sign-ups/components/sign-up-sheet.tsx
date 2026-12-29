import { getSignup, type Signup, type SignupUnit } from "@cendekia/api-client/billing";
import { levelInfo } from "@cendekia/core/organization";
import { formatDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import { estimateMonth } from "@cendekia/ui/lib/subscription-invoice";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { type ReactNode, useState } from "react";

import { DetailSheet, Section } from "~/components/detail-sheet";
import { consoleError, ok, readOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { useModules } from "~/lib/use-modules";
import { usePlans } from "~/lib/use-plans";

import { sameSchool } from "../model/preparation";
import { signUpStates } from "../model/states";
import { AcceptForm, DeclineForm } from "./decision-forms";
import { OperatorForm } from "./operator-form";
import { Preparation, type PreparationStep } from "./preparation";
import { TurnOnCore } from "./turn-on-core";

type OtherStep = Extract<PreparationStep, { kind: "unit" | "agreement" }>;
/** Draws the form of a step that belongs to another feature; the page knows them, this sheet does not. */
export type StepForm = (step: OtherStep, request: Signup, onClose: () => void) => ReactNode;

/** One request in full, the decision it waits for, and after that what the school still needs. */
export function SignUpSheet({
  id,
  stepForm,
  onClose,
}: {
  id: string;
  stepForm: StepForm;
  onClose: () => void;
}) {
  const query = useQuery({
    queryKey: ["billing", "sign-up", id],
    queryFn: () => ok(getSignup(id, readOptions)),
  });
  const [deciding, setDeciding] = useState<"accept" | "decline">();
  const [step, setStep] = useState<PreparationStep>();
  const request = query.data;
  if (!request)
    return (
      <DetailSheet title={m.console_signup()} onClose={onClose}>
        {query.error ? (
          <ListError message={consoleError(query.error)} onRetry={() => void query.refetch()} />
        ) : (
          <ListLoading columns={2} />
        )}
      </DetailSheet>
    );
  const state = signUpStates[request.state];
  const decided = () => setDeciding(undefined);
  const closeStep = () => setStep(undefined);
  return (
    <DetailSheet
      title={request.foundationName}
      status={<Badge tone={state.tone}>{state.label()}</Badge>}
      onClose={onClose}
      actions={<Actions request={request} onDecide={setDeciding} />}
    >
      {request.state === "accepted" && request.foundationId && (
        <Preparation request={request} foundation={request.foundationId} onStep={setStep} />
      )}
      <Facts request={request} />
      <Section title={m.console_unit()}>
        <ul className="divide-y rounded-lg border">
          {request.units.map((unit) => (
            <AskedSchool
              key={unit.npsn ?? unit.nsm}
              unit={unit}
              undecided={request.state === "submitted"}
            />
          ))}
        </ul>
      </Section>
      {deciding === "accept" && <AcceptForm request={request} onClose={decided} />}
      {deciding === "decline" && <DeclineForm request={request} onClose={decided} />}
      {step?.kind === "operator" && (
        <OperatorForm unit={step.unit} contact={request.contact} onClose={closeStep} />
      )}
      {step?.kind === "core" && (
        <TurnOnCore unit={step.unit} agreement={step.agreement} onClose={closeStep} />
      )}
      {(step?.kind === "unit" || step?.kind === "agreement") && stepForm(step, request, closeStep)}
    </DetailSheet>
  );
}

function Actions({
  request,
  onDecide,
}: {
  request: Signup;
  onDecide: (decision: "accept" | "decline") => void;
}) {
  if (request.state === "submitted")
    return (
      <>
        <Button variant="ghost" onClick={() => onDecide("decline")}>
          {m.console_signup_decline()}
        </Button>
        <Button variant="primary" onClick={() => onDecide("accept")}>
          {m.console_signup_accept()}
        </Button>
      </>
    );
  if (!request.foundationId) return null;
  return (
    <Button asChild>
      <Link to="/foundations/$foundationId" params={{ foundationId: request.foundationId }}>
        {m.console_signup_open_foundation()}
      </Link>
    </Button>
  );
}

function Facts({ request }: { request: Signup }) {
  const { plans, planName } = usePlans();
  const modules = useModules();
  const plan = plans.find((item) => item.code === request.planCode);
  const { contact } = request;
  const moduleName = (key: string) => modules.data?.find((item) => item.key === key)?.title ?? key;
  return (
    <FactGrid
      className="@lg:grid-cols-1"
      items={[
        { label: m.console_signup_sent(), value: formatDate(new Date(request.submittedAt)) },
        ...(request.decidedAt
          ? [{ label: m.console_signup_decided(), value: formatDate(new Date(request.decidedAt)) }]
          : []),
        ...(request.declineReason
          ? [{ label: m.console_signup_reason(), value: request.declineReason }]
          : []),
        ...(contact
          ? [
              { label: m.console_signup_contact(), value: `${contact.name}, ${contact.role}` },
              { label: m.console_channel_phone(), value: contact.phone },
              { label: m.console_channel_email(), value: contact.email },
            ]
          : []),
        { label: m.prepaid_plan(), value: planName(request.planCode) },
        ...(plan
          ? [
              {
                label: m.console_signup_estimate(),
                value: formatRupiah(
                  request.units.reduce((sum, unit) => sum + estimateMonth(plan, unit.students), 0),
                ),
              },
            ]
          : []),
        {
          label: m.console_signup_modules_asked(),
          value: request.modules.map(moduleName).join(", "),
        },
        ...(request.note ? [{ label: m.console_note(), value: request.note }] : []),
      ]}
    />
  );
}

/** A school as its sender describes it, marked when somebody already uses its number. */
function AskedSchool({ unit, undecided }: { unit: SignupUnit; undecided: boolean }) {
  const { units, nameOf } = useDirectory();
  const taken = undecided ? sameSchool(unit, units) : undefined;
  return (
    <li className="grid gap-1 px-3 py-2.5 text-sm">
      <span className="flex flex-wrap justify-between gap-x-3">
        <span className="font-medium wrap-anywhere">{unit.name}</span>
        <span className="text-muted-foreground tabular">
          {m.console_signup_students({ count: formatNumber(unit.students) })}
        </span>
      </span>
      <span className="text-muted-foreground tabular">
        {[
          levelInfo(unit.level).label,
          unit.npsn && `NPSN ${unit.npsn}`,
          unit.nsm && `NSM ${unit.nsm}`,
        ]
          .filter(Boolean)
          .join(", ")}
      </span>
      {taken && (
        <span className="text-warning-ink">
          {m.console_signup_taken({ school: taken.name, foundation: nameOf(taken.foundationId) })}
        </span>
      )}
    </li>
  );
}
