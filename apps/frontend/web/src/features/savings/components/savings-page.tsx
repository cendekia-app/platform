import { m } from "@cendekia/i18n/messages";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@cendekia/ui/components/card";

import { FeatureBoundary } from "~/components/states/feature-boundary";
import { useActiveUnit } from "~/hooks";

import { usePendingDeposits } from "../hooks/use-pending-deposits";
import { DepositForm } from "./deposit-form";

/** `canDeposit` comes from the shell: readers get the page without the form (spec 0006 UX-002, spec 0031 FR-007). */
export function SavingsPage({ canDeposit }: { canDeposit: boolean }) {
  const [unit] = useActiveUnit();
  const pending = usePendingDeposits();
  return (
    <FeatureBoundary>
      <div className="flex flex-col gap-6">
        <header>
          <h1 className="text-xl font-semibold">{m.savings_title()}</h1>
          <p className="text-sm text-muted-foreground">{m.savings_description()}</p>
        </header>
        {canDeposit && (
          <Card>
            <CardHeader>
              <CardTitle>{m.deposit_card_title()}</CardTitle>
              <CardDescription>{m.deposit_card_description()}</CardDescription>
            </CardHeader>
            <CardContent>
              {/* One form per unit: accounts belong to one unit, so a switch starts with that unit's own lines. */}
              <DepositForm key={unit ?? ""} unit={unit} pending={pending} />
            </CardContent>
          </Card>
        )}
      </div>
    </FeatureBoundary>
  );
}
