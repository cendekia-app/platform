import type { Signup, SignupUnit } from "@cendekia/api-client/billing";
import type { Activation, Agreement } from "@cendekia/api-client/entitlement";
import type { UnitSummary } from "@cendekia/api-client/org";
import { levelInfo } from "@cendekia/core/organization";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { CheckCircleIcon } from "@heroicons/react/20/solid";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { Section } from "~/components/detail-sheet";
import { consoleError } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { useActivations } from "~/lib/use-activations";
import { useAgreements } from "~/lib/use-agreements";

import { readFirstOperator } from "../model/first-operator";
import { sameSchool } from "../model/preparation";

export type PreparationStep =
  | { kind: "unit"; asked: SignupUnit }
  | { kind: "agreement" }
  | { kind: "core"; unit: UnitSummary; agreement: Agreement }
  | { kind: "operator"; unit: UnitSummary };

/**
 * What a school still needs before it can start. Nothing here is stored: every line is read from the foundation itself, so
 * work done on another page counts too (spec 0052 FR-007).
 */
export function Preparation({
  request,
  foundation,
  onStep,
}: {
  request: Signup;
  foundation: string;
  onStep: (step: PreparationStep) => void;
}) {
  const { query, units } = useDirectory();
  const agreements = useAgreements();
  const agreement = agreements.data?.find((item) => item.foundationId === foundation);
  const activations = useActivations(agreement?.id);
  const own = units.filter((unit) => unit.foundationId === foundation);
  const licence = (
    <Button asChild size="sm" variant="ghost">
      <Link
        to="/foundations/$foundationId"
        params={{ foundationId: foundation }}
        search={{ tab: "licence" }}
      >
        {m.console_signup_modules()}
      </Link>
    </Button>
  );
  return (
    <Section title={m.console_signup_preparation()}>
      {query.isPending || agreements.isPending || activations.isLoading ? (
        <Skeleton className="h-32 rounded-lg" />
      ) : (
        <ul className="divide-y rounded-lg border">
          <Step
            done={!!agreement}
            title={m.console_agreements()}
            note={agreement ? agreement.reference : m.console_signup_agreement_todo()}
            action={
              agreement ? (
                licence
              ) : (
                <Button size="sm" onClick={() => onStep({ kind: "agreement" })}>
                  {m.console_signup_agreement_add()}
                </Button>
              )
            }
          />
          {request.units.map((asked) => {
            const unit = sameSchool(asked, own);
            return unit ? (
              <School
                key={unit.id}
                unit={unit}
                agreement={agreement}
                core={activations.data?.find(
                  (item) => item.unitId === unit.id && item.module === "core",
                )}
                onStep={onStep}
              />
            ) : (
              <Step
                key={asked.npsn ?? asked.nsm}
                title={asked.name}
                note={m.console_signup_unit_todo({ level: levelInfo(asked.level).label })}
                action={
                  <Button size="sm" onClick={() => onStep({ kind: "unit", asked })}>
                    {m.console_unit_new()}
                  </Button>
                }
              />
            );
          })}
        </ul>
      )}
    </Section>
  );
}

/** A school that exists: first its basic data is turned on, because without it nobody can be recorded, then its operator. */
function School({
  unit,
  agreement,
  core,
  onStep,
}: {
  unit: UnitSummary;
  agreement: Agreement | undefined;
  core: Activation | undefined;
  onStep: (step: PreparationStep) => void;
}) {
  if (!agreement) return <Step title={unit.name} note={m.console_signup_core_waits()} />;
  if (!core)
    return (
      <Step
        title={unit.name}
        note={m.console_signup_core_todo()}
        action={
          <Button size="sm" onClick={() => onStep({ kind: "core", unit, agreement })}>
            {m.console_signup_core_turn_on()}
          </Button>
        }
      />
    );
  if (core.state !== "active")
    return (
      <Step
        title={unit.name}
        note={m.student_range({
          from: formatDate(new Date(core.startsOn)),
          to: formatDate(new Date(core.endsOn)),
        })}
      />
    );
  return <Operator unit={unit} onInvite={() => onStep({ kind: "operator", unit })} />;
}

/** The person who will run a school's data, and how far their invitation is. */
function Operator({ unit, onInvite }: { unit: UnitSummary; onInvite: () => void }) {
  const query = useQuery({
    queryKey: ["first-operator", unit.id],
    queryFn: () => readFirstOperator(unit.id),
  });
  const now = query.data;
  if (!now)
    return (
      <Step
        title={unit.name}
        note={query.error ? consoleError(query.error) : <Skeleton className="h-4 w-40" />}
      />
    );
  if (now.state === "none")
    return (
      <Step
        title={unit.name}
        note={m.console_signup_operator_todo()}
        action={
          <Button size="sm" onClick={onInvite}>
            {m.console_signup_operator_invite()}
          </Button>
        }
      />
    );
  return (
    <Step
      done
      title={unit.name}
      note={
        now.state === "invited"
          ? m.console_signup_operator_invited({ email: now.email })
          : m.console_signup_operator_joined()
      }
    />
  );
}

function Step({
  done,
  title,
  note,
  action,
}: {
  done?: boolean;
  title: string;
  note: ReactNode;
  action?: ReactNode;
}) {
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-2 px-3 py-2.5 text-sm">
      {done ? (
        <CheckCircleIcon aria-hidden className="size-5 shrink-0 text-success" />
      ) : (
        <span aria-hidden className="m-0.5 size-4 shrink-0 rounded-full border-2" />
      )}
      <span className="grid min-w-40 flex-1 gap-0.5">
        <span className="font-medium wrap-anywhere">
          {title}
          {done && <span className="sr-only">, {m.console_signup_done()}</span>}
        </span>
        <span className="wrap-anywhere text-muted-foreground">{note}</span>
      </span>
      {action}
    </li>
  );
}
