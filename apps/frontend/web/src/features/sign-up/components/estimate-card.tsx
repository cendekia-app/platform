import type { PublishedPlan } from "@cendekia/api-client/billing";
import { levelInfo } from "@cendekia/core/organization";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { estimateMonth } from "@cendekia/ui/lib/subscription-invoice";
import { CalculatorIcon } from "@phosphor-icons/react";
import type { ReactNode } from "react";

import { type DraftUnit, studentCount } from "../model/draft";

/** What the schools typed so far would cost in a month (spec 0052 FR-002). */
export function EstimateCard({
  plan,
  units,
  children,
}: {
  plan: PublishedPlan;
  units: DraftUnit[];
  children?: ReactNode;
}) {
  const lines = units.flatMap((unit) => {
    const students = studentCount(unit.students);
    return students ? [{ ...unit, students, amount: estimateMonth(plan, students) }] : [];
  });
  const total = lines.reduce((sum, line) => sum + line.amount, 0);
  return (
    <Card className="lg:sticky lg:top-6">
      <CardHeader icon={<CalculatorIcon />} title={m.signup_estimate()} />
      <CardBody className="gap-4">
        <p aria-live="polite" className="flex flex-wrap items-baseline gap-x-2">
          <span className="text-3xl font-semibold tracking-tight tabular">
            {formatRupiah(total)}
          </span>
          <span className="text-sm text-muted-foreground">{m.signup_per_month()}</span>
        </p>
        {(lines.length > 0 || plan.onboardingFee > 0) && (
          <dl className="grid gap-2 border-t border-border pt-4 text-sm">
            {lines.map((line) => (
              <div key={line.key} className="flex justify-between gap-3">
                <dt className="min-w-0 text-muted-foreground">
                  {m.signup_line({
                    level: levelInfo(line.level).label,
                    students: formatNumber(line.students),
                  })}
                </dt>
                <dd className="shrink-0 tabular">{formatRupiah(line.amount)}</dd>
              </div>
            ))}
            {plan.onboardingFee > 0 && (
              <div className="flex justify-between gap-3">
                <dt className="min-w-0 text-muted-foreground">
                  {m.sub_inv_onboarding()}
                  <span className="block text-xs">{m.sub_inv_onboarding_hint()}</span>
                </dt>
                <dd className="shrink-0 tabular">{formatRupiah(plan.onboardingFee)}</dd>
              </div>
            )}
          </dl>
        )}
        {children}
        <p className="text-xs text-pretty text-muted-foreground">
          {plan.unitFloorMonth > 0 &&
            m.signup_floor({ amount: formatRupiah(plan.unitFloorMonth) }) + " "}
          {m.signup_estimate_note()}
        </p>
      </CardBody>
    </Card>
  );
}
