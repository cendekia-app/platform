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

export function SavingsPage() {
  const [unit] = useActiveUnit();
  const pending = usePendingDeposits();
  return (
    <FeatureBoundary>
      <div className="flex flex-col gap-6">
        <header>
          <h1 className="text-xl font-semibold">{m.savings_title()}</h1>
          <p className="text-sm text-muted-foreground">{m.savings_description()}</p>
        </header>
        <Card>
          <CardHeader>
            <CardTitle>{m.deposit_card_title()}</CardTitle>
            <CardDescription>{m.deposit_card_description()}</CardDescription>
          </CardHeader>
          <CardContent>
            {/* One form per unit and confirmed deposit: accounts belong to one unit, so a switch starts with that
                unit's own lines, and a confirmation starts the unit's next deposit empty. */}
            <DepositForm
              key={`${unit ?? ""}:${pending.confirmed(unit ?? "")}`}
              unit={unit ?? ""}
              pending={pending}
            />
          </CardContent>
        </Card>
      </div>
    </FeatureBoundary>
  );
}
