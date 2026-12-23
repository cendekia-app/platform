import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useMemo, useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { ErrorState } from "~/components/states/error-state";

import { useWithdrawalList, useWithdrawalTerms } from "../hooks/use-withdrawals";
import { DeskBoard } from "./desk-board";
import { WithdrawalFormSheet } from "./withdrawal-form-sheet";

type Props = { canCreate: boolean; canApprove: boolean; canCancel: boolean };

/** Withdrawals (spec 0013 FR-017..020): record at the desk, approve with the guardian's PIN, pay out. */
export function WithdrawalsPage({ unit, ...rest }: Props & { unit: string | null }) {
  if (!unit) {
    return (
      <Page>
        <PageHeader title={m.nav_withdrawals()} />
        <Block>
          <Card className="p-5 text-sm text-muted-foreground">{m.withdrawal_pick_unit()}</Card>
        </Block>
      </Page>
    );
  }
  return <Desk unit={unit} {...rest} />;
}

function Desk({ unit, canCreate, canApprove, canCancel }: Props & { unit: string }) {
  const terms = useWithdrawalTerms(unit);
  const [formOpen, setFormOpen] = useState(false);
  const [openId, setOpenId] = useState<string | null>(null);
  // An unreadable policy does not block the desk: the server enforces it on save.
  const allowed = canCreate && !terms.isPending && terms.data?.enabled !== false;

  const record = useMemo(
    () => (
      <Button variant="primary" onClick={() => setFormOpen(true)}>
        <PlusIcon />
        {m.withdrawal_record()}
      </Button>
    ),
    [],
  );
  const headerAction = useMemo(() => <span className="max-sm:hidden">{record}</span>, [record]);
  const limit = terms.data?.maxPerTransaction;

  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_withdrawals()}
        meta={
          terms.data
            ? [
                limit == null
                  ? m.withdrawal_no_limit()
                  : m.withdrawal_limit_meta({ amount: formatRupiah(limit) }),
              ]
            : []
        }
        actions={allowed ? headerAction : undefined}
      />
      {terms.data && !terms.data.enabled && (
        <Card className="p-4 text-sm">{m.withdrawal_disabled()}</Card>
      )}
      <Board
        unit={unit}
        openId={openId}
        onOpen={setOpenId}
        canApprove={canApprove}
        canCancel={canCancel}
      />
      {allowed && <ActionDock>{record}</ActionDock>}
      {(allowed || formOpen) && (
        <WithdrawalFormSheet
          unit={unit}
          maxPerTransaction={terms.data?.maxPerTransaction ?? null}
          open={formOpen}
          onOpenChange={setFormOpen}
          onOpenRequest={setOpenId}
        />
      )}
    </Page>
  );
}

function Board(props: Omit<Parameters<typeof DeskBoard>[0], "rows" | "more">) {
  const { rows, query } = useWithdrawalList(props.unit);
  const { fetchNextPage, isFetchingNextPage } = query;
  const more = useMemo(
    () => (
      <Button loading={isFetchingNextPage} onClick={() => void fetchNextPage()}>
        {m.withdrawal_more()}
      </Button>
    ),
    [fetchNextPage, isFetchingNextPage],
  );
  if (query.isPending) {
    return (
      <SkeletonGroup>
        <Skeleton className="h-14" />
        <Skeleton className="h-16" />
        <Skeleton className="h-16" />
        <Skeleton className="h-16" />
      </SkeletonGroup>
    );
  }
  // A failed refresh keeps the board mounted: it may hold an unresolved cancellation.
  if (query.isError && !query.data) return <ErrorState onRetry={() => void query.refetch()} />;
  return <DeskBoard {...props} rows={rows} more={query.hasNextPage ? more : null} />;
}
