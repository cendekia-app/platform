import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { Block, Page, PageHeader } from "~/components/page/page";

import { demoWithdrawals } from "../hooks/demo-withdrawals";
import type {
  CashSource,
  CreateWithdrawalInput,
  WithdrawalRepository,
} from "../model/withdrawal-repository";
import { DeskBoard } from "./desk-board";
import { WithdrawalFormSheet } from "./withdrawal-form-sheet";

type WithdrawalsPageProps = {
  viewerName: string | null;
  cashSource?: CashSource;
  canCreate: boolean;
  canApprove: boolean;
  canCancel: boolean;
};

/**
 * Withdrawals (spec 0013 FR-017..020): a teller or treasurer records the request, the guardian
 * approves it at the desk with their PIN, and cash leaves the safe or teller drawer.
 * Live withdrawals, PIN verification, and approvals stay truthfully gated until the API ships.
 */
export function WithdrawalsPage({
  viewerName,
  cashSource = "safe",
  canCreate,
  canApprove,
  canCancel,
}: WithdrawalsPageProps) {
  const [repository] = useState<WithdrawalRepository | null>(() =>
    import.meta.env.VITE_API_MOCK === "true" ? demoWithdrawals() : null,
  );

  if (!repository) {
    return (
      <Page>
        <PageHeader title={m.nav_withdrawals()} />
        <Block>
          <Card className="p-5 text-sm text-muted-foreground">{m.withdrawal_live()}</Card>
        </Block>
      </Page>
    );
  }

  return (
    <WithdrawalsDesk
      repository={repository}
      viewerName={viewerName}
      cashSource={cashSource}
      canCreate={canCreate}
      canApprove={canApprove}
      canCancel={canCancel}
    />
  );
}

export function WithdrawalsDesk({
  repository,
  viewerName,
  cashSource = "safe",
  canCreate,
  canApprove,
  canCancel,
}: {
  repository: WithdrawalRepository;
  viewerName: string | null;
  cashSource?: CashSource;
  canCreate: boolean;
  canApprove: boolean;
  canCancel: boolean;
}) {
  const [rows, setRows] = useState(() => repository.list());
  const [formOpen, setFormOpen] = useState(false);

  const handleSave = (input: CreateWithdrawalInput) => {
    repository.create(input);
    setRows(repository.list());
    toast.success(m.withdrawal_toast_recorded(), {
      description: m.withdrawal_toast_recorded_desc(),
    });
  };

  const recordButton = useMemo(
    () =>
      canCreate ? (
        <Button variant="primary" onClick={() => setFormOpen(true)}>
          <PlusIcon />
          {m.withdrawal_record()}
        </Button>
      ) : undefined,
    [canCreate],
  );

  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_withdrawals()}
        meta={[m.withdrawal_limit_meta({ amount: formatRupiah(repository.maxPerTransaction) })]}
        actions={recordButton}
      />
      <DeskBoard
        rows={rows}
        viewerName={viewerName}
        canApprove={canApprove}
        canCancel={canCancel}
        maxPinAttempts={repository.maxPinAttempts}
        demoPinHint={repository.demoPinHint}
        onCancel={(id) => setRows(repository.cancel(id))}
        onRestore={(id) => setRows(repository.restore(id))}
        onVerifyPin={(id, pin) => {
          const result = repository.verifyPin(id, pin);
          if (result.ok) setRows(result.rows);
          return result;
        }}
        onDecline={(id) => setRows(repository.decline(id))}
      />
      {canCreate && (
        <WithdrawalFormSheet
          open={formOpen}
          onOpenChange={setFormOpen}
          students={repository.students()}
          maxPerTransaction={repository.maxPerTransaction}
          from={cashSource}
          requester={viewerName ?? "Sri Rahayu"}
          onSave={handleSave}
        />
      )}
    </Page>
  );
}
