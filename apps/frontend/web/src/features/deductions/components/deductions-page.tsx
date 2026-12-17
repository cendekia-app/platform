import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { Block, Page, PageHeader } from "~/components/page/page";

import { demoDeductions } from "../hooks/demo-deductions";
import type { CreateDeductionBatchInput, DeductionRepository } from "../model/deduction-repository";
import { DeductionBoard } from "./deduction-board";
import { DeductionFormSheet } from "./deduction-form-sheet";

type DeductionsPageProps = {
  viewerName: string | null;
  canCreate: boolean;
  canApprove: boolean;
  canCancel: boolean;
};

/**
 * Deductions (spec 0013 FR-006..016): the treasurer asks to charge one student or a whole class for
 * an active purpose; each charge waits for its guardian's PIN at the desk before balances move.
 */
export function DeductionsPage({
  viewerName,
  canCreate,
  canApprove,
  canCancel,
}: DeductionsPageProps) {
  const [repository] = useState<DeductionRepository | null>(() =>
    import.meta.env.VITE_API_MOCK === "true" ? demoDeductions() : null,
  );

  if (!repository) {
    return (
      <Page>
        <PageHeader title={m.nav_deductions()} />
        <Block>
          <Card className="p-5 text-sm text-muted-foreground">{m.deduction_live()}</Card>
        </Block>
      </Page>
    );
  }

  return (
    <DeductionsDesk
      repository={repository}
      viewerName={viewerName}
      canCreate={canCreate}
      canApprove={canApprove}
      canCancel={canCancel}
    />
  );
}

export function DeductionsDesk({
  repository,
  viewerName,
  canCreate,
  canApprove,
  canCancel,
}: {
  repository: DeductionRepository;
  viewerName: string | null;
  canCreate: boolean;
  canApprove: boolean;
  canCancel: boolean;
}) {
  const [rows, setRows] = useState(() => repository.list());
  const [formOpen, setFormOpen] = useState(false);

  const requestAction = useMemo(
    () =>
      canCreate ? (
        <Button variant="primary" onClick={() => setFormOpen(true)}>
          <PlusIcon />
          {m.deduction_request_action()}
        </Button>
      ) : null,
    [canCreate],
  );

  const handleSaveBatch = (input: CreateDeductionBatchInput) => {
    const { created, rows: nextRows } = repository.createBatch(input);
    setRows(nextRows);
    toast.success(m.deduction_toast_created({ count: created.length }), {
      description: m.deduction_toast_created_desc(),
    });
  };

  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_deductions()}
        meta={[m.deduction_expiry_meta(), m.deduction_demo()]}
        actions={requestAction}
      />
      <DeductionBoard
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
        <DeductionFormSheet
          open={formOpen}
          onOpenChange={setFormOpen}
          purposes={repository.activePurposes()}
          students={repository.students()}
          requester={viewerName ?? "Sri Rahayu"}
          onSave={handleSaveBatch}
        />
      )}
    </Page>
  );
}
