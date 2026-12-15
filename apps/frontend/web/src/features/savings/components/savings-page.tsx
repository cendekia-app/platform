import { formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@cendekia/ui/components/card";
import { useMemo } from "react";

import { Block, Page, PageHeader, updatedAt } from "~/components/page/page";
import { FeatureBoundary } from "~/components/states/feature-boundary";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import { usePendingDeposits } from "../hooks/use-pending-deposits";
import { useSavingsAccounts } from "../hooks/use-savings-accounts";
import { AccountsCard } from "./accounts-card";
import { DepositForm } from "./deposit-form";

/** `canDeposit` comes from the shell: readers get the page without the form (spec 0006 UX-002, spec 0031 FR-007). */
export function SavingsPage({
  canDeposit,
  offlineUnit,
}: {
  canDeposit: boolean;
  offlineUnit?: string | null;
}) {
  const [unit] = useActiveUnit();
  const pending = usePendingDeposits();
  const accounts = useSavingsAccounts();
  const { savings } = useRepositories();
  const offline = useMemo(
    () =>
      canDeposit && offlineUnit && offlineUnit === unit
        ? savings.offlineIntentsFor?.(offlineUnit)
        : null,
    [canDeposit, offlineUnit, savings, unit],
  );
  return (
    <FeatureBoundary>
      <Page>
        <PageHeader
          title={m.savings_title()}
          meta={
            accounts.dataUpdatedAt
              ? [updatedAt(formatTime(new Date(accounts.dataUpdatedAt)))]
              : undefined
          }
        />
        {canDeposit && (
          <Block>
            <Card>
              <CardHeader>
                <CardTitle>{m.deposit_card_title()}</CardTitle>
                <CardDescription>{m.deposit_card_description()}</CardDescription>
              </CardHeader>
              <CardContent>
                {/* One form per unit: accounts belong to one unit, so a switch starts with that unit's own lines. */}
                <DepositForm key={unit ?? ""} unit={unit} pending={pending} offline={offline} />
              </CardContent>
            </Card>
          </Block>
        )}
        <Block>
          <AccountsCard
            accounts={accounts.data ?? []}
            unavailable={accounts.data === null}
            loading={accounts.isPending}
            error={accounts.isError}
            onRetry={() => void accounts.refetch()}
          />
        </Block>
      </Page>
    </FeatureBoundary>
  );
}
