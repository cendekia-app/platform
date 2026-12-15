import { formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@cendekia/ui/components/card";
import { WarningIcon } from "@phosphor-icons/react";

import { Block, Page, PageHeader, updatedAt } from "~/components/page/page";
import { FeatureBoundary } from "~/components/states/feature-boundary";
import { useActiveUnit } from "~/hooks";

import { usePendingDeposits } from "../hooks/use-pending-deposits";
import { useSavingsAccounts } from "../hooks/use-savings-accounts";
import { AccountsCard } from "./accounts-card";
import { DepositForm } from "./deposit-form";

/** `canDeposit` comes from the shell: readers get the page without the form (spec 0006 UX-002, spec 0031 FR-007). */
export function SavingsPage({
  canDeposit,
  isModuleLapsed = false,
}: {
  canDeposit: boolean;
  isModuleLapsed?: boolean;
}) {
  const [unit] = useActiveUnit();
  const pending = usePendingDeposits();
  const accounts = useSavingsAccounts();
  return (
    <FeatureBoundary>
      <Page>
        <PageHeader
          title={canDeposit ? m.nav_class_deposits() : m.savings_title()}
          meta={
            accounts.isSuccess && accounts.data !== null && accounts.dataUpdatedAt
              ? [updatedAt(formatTime(new Date(accounts.dataUpdatedAt)))]
              : undefined
          }
        />
        {isModuleLapsed && (
          <Block>
            <output className="flex items-start gap-2 rounded-lg bg-warning-soft p-3 text-sm text-foreground">
              <WarningIcon aria-hidden className="mt-0.5 size-5 shrink-0 text-warning" />
              <span className="min-w-0">{m.savings_module_expired()}</span>
            </output>
          </Block>
        )}
        {canDeposit && (
          <Block>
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
          </Block>
        )}
        <Block>
          <AccountsCard
            accounts={accounts.data ?? []}
            unavailable={accounts.data === null}
            loading={accounts.isPending}
            error={accounts.isError}
            exportAvailable={accounts.isSuccess && accounts.fetchStatus === "idle"}
            onRetry={() => void accounts.refetch()}
          />
        </Block>
      </Page>
    </FeatureBoundary>
  );
}
