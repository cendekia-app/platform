import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useState } from "react";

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
  const { rows, query } = useWithdrawalList(unit);
  const [formOpen, setFormOpen] = useState(false);
  const [openId, setOpenId] = useState<string | null>(null);
  // An unreadable policy does not block the desk: the server enforces it on save.
  const allowed = canCreate && !terms.isPending && terms.data?.enabled !== false;

  const record = (
    <Button variant="primary" onClick={() => setFormOpen(true)}>
      <PlusIcon />
      {m.withdrawal_record()}
    </Button>
  );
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
        actions={allowed ? <span className="max-sm:hidden">{record}</span> : undefined}
      />
      {terms.data && !terms.data.enabled && (
        <Card className="p-4 text-sm">{m.withdrawal_disabled()}</Card>
      )}
      {query.isPending ? (
        <SkeletonGroup>
          <Skeleton className="h-14" />
          <Skeleton className="h-16" />
          <Skeleton className="h-16" />
          <Skeleton className="h-16" />
        </SkeletonGroup>
      ) : query.isError ? (
        <ErrorState onRetry={() => void query.refetch()} />
      ) : (
        <DeskBoard
          unit={unit}
          rows={rows}
          openId={openId}
          onOpen={setOpenId}
          canApprove={canApprove}
          canCancel={canCancel}
          more={
            query.hasNextPage ? (
              <Button loading={query.isFetchingNextPage} onClick={() => void query.fetchNextPage()}>
                {m.withdrawal_more()}
              </Button>
            ) : null
          }
        />
      )}
      {allowed && (
        <>
          <ActionDock>{record}</ActionDock>
          <WithdrawalFormSheet
            unit={unit}
            maxPerTransaction={terms.data?.maxPerTransaction ?? null}
            open={formOpen}
            onOpenChange={setFormOpen}
            onOpenRequest={setOpenId}
          />
        </>
      )}
    </Page>
  );
}
