import { formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { useMemo } from "react";

import { refusalOf } from "~/api/errors";
import { Block, Page, PageHeader, updatedAt } from "~/components/page/page";
import { FeatureBoundary } from "~/components/states/feature-boundary";
import { useActiveUnit, useClassScope } from "~/hooks";

import { usePendingDeposits } from "../hooks/use-pending-deposits";
import { useSavingsAccounts } from "../hooks/use-savings-accounts";
import { AccountsCard } from "./accounts-card";
import { DepositForm } from "./deposit-form";

/** `canDeposit` comes from the shell: readers get the page without the form (spec 0006 UX-002, spec 0031 FR-007). */
export function SavingsPage({ canDeposit }: { canDeposit: boolean }) {
  const [unit] = useActiveUnit();
  const pending = usePendingDeposits();
  const scope = useClassScope();
  // The API narrows by class group id; a source that ignores it (the demo) is narrowed here by class name.
  const accounts = useSavingsAccounts(scope.classGroupId);
  const narrowedBy = scope.chosen ? scope.className : null;
  const rows = accounts.data;
  const inScope = useMemo(
    () => (rows && narrowedBy ? rows.filter((a) => a.classGroup === narrowedBy) : rows),
    [rows, narrowedBy],
  );
  if (accounts.error && refusalOf(accounts.error) === "forbidden") {
    return (
      <Page>
        <PageHeader title={m.savings_title()} />
        <EmptyState
          title={m.status_forbidden_title()}
          description={m.status_forbidden_description()}
        />
      </Page>
    );
  }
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
                <DepositForm
                  key={`${unit ?? ""}:${scope.classGroupId ?? ""}`}
                  unit={unit}
                  pending={pending}
                  classGroupId={scope.classGroupId}
                  className={scope.chosen ? scope.className : null}
                  accounts={inScope ?? []}
                />
              </CardContent>
            </Card>
          </Block>
        )}
        <Block>
          {/* Search and Rombel belong to this directory; reusable column/density preferences keep their storage key. */}
          <AccountsCard
            key={unit ?? ""}
            accounts={inScope ?? []}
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
