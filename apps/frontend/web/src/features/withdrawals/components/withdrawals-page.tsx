import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { PlusIcon } from "@phosphor-icons/react";
import { useMemo, useState } from "react";

import type { DeskRequest } from "~/components/desk/desk-request";
import { LiveDeskBoard } from "~/components/desk/live-desk-board";
import { PageMessage } from "~/components/states/page-message";
import { useRepositories } from "~/providers/repositories";

import { useWithdrawalTerms } from "../hooks/use-withdrawals";
import type { WithdrawalTerms } from "../model/withdrawal-repository";
import { WithdrawalFormSheet } from "./withdrawal-form-sheet";

type Props = { canCreate: boolean; canApprove: boolean; canCancel: boolean };

/** Withdrawals (spec 0013 FR-017..020): record at the desk, approve with the guardian's PIN, pay out. */
export function WithdrawalsPage({ unit, ...rest }: Props & { unit: string | null }) {
  if (!unit) {
    return (
      <Page>
        <PageHeader title={m.nav_withdrawals()} />
        <Block>
          <PageMessage>{m.withdrawal_pick_unit()}</PageMessage>
        </Block>
      </Page>
    );
  }
  return <Desk unit={unit} {...rest} />;
}

function termsMeta(terms: WithdrawalTerms | undefined): string[] {
  if (!terms) return [];
  return [
    terms.maxPerTransaction == null
      ? m.withdrawal_no_limit()
      : m.withdrawal_limit_meta({ amount: formatRupiah(terms.maxPerTransaction) }),
  ];
}

function Desk({ unit, canCreate, canApprove, canCancel }: Props & { unit: string }) {
  const { withdrawals } = useRepositories();
  const terms = useWithdrawalTerms(unit);
  const [formOpen, setFormOpen] = useState(false);
  const [opened, setOpened] = useState<{ id: string; fallback?: DeskRequest } | null>(null);
  // An unreadable policy does not block the desk: the server enforces it on save.
  const allowed = canCreate && !terms.isPending && terms.data?.enabled !== false;

  const record = useMemo(
    () => (
      <Button variant="primary" onClick={() => setFormOpen(true)}>
        <PlusIcon aria-hidden />
        {m.withdrawal_record()}
      </Button>
    ),
    [],
  );
  const headerAction = useMemo(() => <span className="max-sm:hidden">{record}</span>, [record]);

  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_withdrawals()}
        meta={termsMeta(terms.data)}
        actions={allowed ? headerAction : undefined}
      />
      {terms.data && !terms.data.enabled && (
        <Card pad>
          <p className="text-sm text-muted-foreground">{m.withdrawal_disabled()}</p>
        </Card>
      )}
      <LiveDeskBoard
        unit={unit}
        kind="withdrawal"
        port={withdrawals}
        openId={opened?.id ?? null}
        openedFallback={opened?.fallback ?? null}
        onOpen={(id) => setOpened(id ? { id } : null)}
        canApprove={canApprove}
        canCancel={canCancel}
      />
      {allowed && <ActionDock>{record}</ActionDock>}
      {(allowed || formOpen) && (
        <WithdrawalFormSheet
          unit={unit}
          maxPerTransaction={terms.data?.maxPerTransaction}
          open={formOpen}
          onOpenChange={setFormOpen}
          onOpenRequest={(saved) => setOpened({ id: saved.id, fallback: saved })}
        />
      )}
    </Page>
  );
}
