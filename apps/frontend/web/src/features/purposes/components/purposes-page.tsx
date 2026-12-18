import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Cell, Table, type Column } from "@cendekia/ui/components/table";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { Money } from "~/components/dashboard/money";
import { Block, Page, PageHeader } from "~/components/page/page";

import { demoPurposes } from "../hooks/demo-purposes";
import type {
  ProposePurposeInput,
  PurposeAction,
  PurposeRepository,
  PurposeStatus,
  SavingsPurpose,
} from "../model/purpose-repository";
import { ProposePurposeDialog } from "./propose-purpose-dialog";

function purposeStatusMeta(status: PurposeStatus): { label: string; tone: BadgeTone } {
  if (status === "active") return { label: m.purpose_status_active(), tone: "success" };
  if (status === "proposed") return { label: m.purpose_status_proposed(), tone: "info" };
  if (status === "rejected") return { label: m.purpose_status_rejected(), tone: "danger" };
  return { label: m.purpose_status_deactivated(), tone: "neutral" };
}

function purposeActionLabel(action: PurposeAction): string {
  if (action === "activate") return m.purpose_action_activate();
  if (action === "deactivate") return m.purpose_action_deactivate();
  return m.purpose_action_reactivate();
}

type PurposesPageProps = {
  viewerName: string | null;
  canPropose: boolean;
};

/**
 * Purposes (keperluan, spec 0013 FR-001..005): what a savings balance may be deducted for.
 * The operator proposes adding, deactivating, or reactivating a purpose; the principal decides.
 * A purpose is never deleted or renamed (BR-005).
 */
export function PurposesPage({ viewerName, canPropose }: PurposesPageProps) {
  const [repository] = useState<PurposeRepository | null>(() =>
    import.meta.env.VITE_API_MOCK === "true" ? demoPurposes() : null,
  );

  if (!repository) {
    return (
      <Page>
        <PageHeader title={m.nav_purposes()} />
        <Block>
          <Card className="p-5 text-sm text-muted-foreground">{m.purpose_live()}</Card>
        </Block>
      </Page>
    );
  }

  return (
    <PurposesCatalog repository={repository} viewerName={viewerName} canPropose={canPropose} />
  );
}

export function PurposesCatalog({
  repository,
  viewerName,
  canPropose,
}: {
  repository: PurposeRepository;
  viewerName: string | null;
  canPropose: boolean;
}) {
  const [rows, setRows] = useState(() => repository.list());
  const [dialogOpen, setDialogOpen] = useState(false);

  const columns: Column[] = useMemo(
    () => [
      { key: "name", label: m.purpose_col_name() },
      { key: "status", label: m.purpose_col_status() },
      { key: "limit", label: m.purpose_col_limit(), align: "right" },
      { key: "uses", label: m.purpose_col_uses(), align: "right" },
      { key: "collected", label: m.purpose_col_collected(), align: "right" },
      { key: "action", label: m.purpose_col_action(), align: "right" },
    ],
    [],
  );

  const proposeAction = useMemo(
    () =>
      canPropose ? (
        <Button variant="primary" onClick={() => setDialogOpen(true)}>
          <PlusIcon />
          {m.purpose_propose_action()}
        </Button>
      ) : null,
    [canPropose],
  );

  const handleProposeStatus = (purpose: SavingsPurpose) => {
    const result = repository.proposeStatusChange(purpose.id);
    if (!result) return;
    setRows(result.rows);
    toast.success(purposeActionLabel(result.action), {
      description: m.purpose_toast_status_desc({ name: purpose.name }),
    });
  };

  const handleCreate = (input: ProposePurposeInput) => {
    setRows(repository.propose(input));
    toast.success(m.purpose_toast_proposed(), {
      description: m.purpose_toast_proposed_desc(),
    });
  };

  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_purposes()} actions={proposeAction} />
      <Block>
        <Card>
          <CardHeader title={m.purpose_list_title()} />
          <Table
            minWidth="min-w-3xl [&_td]:whitespace-nowrap"
            caption={m.purpose_list_title()}
            columns={columns}
          >
            {rows.map((purpose) => (
              <PurposeRow
                key={purpose.id}
                purpose={purpose}
                canPropose={canPropose}
                onProposeStatus={handleProposeStatus}
              />
            ))}
          </Table>
        </Card>
      </Block>
      {canPropose && (
        <ProposePurposeDialog
          open={dialogOpen}
          onOpenChange={setDialogOpen}
          existingNames={rows.map((row) => row.name)}
          proposer={viewerName ?? "Nur Fadilah"}
          onSubmit={handleCreate}
        />
      )}
    </Page>
  );
}

function PurposeRow({
  purpose,
  canPropose,
  onProposeStatus,
}: {
  purpose: SavingsPurpose;
  canPropose: boolean;
  onProposeStatus: (purpose: SavingsPurpose) => void;
}) {
  const status = purposeStatusMeta(purpose.status);
  const canToggle =
    canPropose &&
    !purpose.pending &&
    (purpose.status === "active" || purpose.status === "deactivated");

  return (
    <tr>
      <Cell strong>{purpose.name}</Cell>
      <Cell>
        <span className="flex flex-wrap items-center gap-1.5">
          <Badge tone={status.tone}>{status.label}</Badge>
          {purpose.pending && purpose.status !== "proposed" && (
            <Badge tone="warning">{purposeActionLabel(purpose.pending)}</Badge>
          )}
        </span>
      </Cell>
      <Cell align="right">
        {purpose.max ? <Money value={purpose.max} /> : m.purpose_no_limit()}
      </Cell>
      <Cell align="right" muted>
        {m.purpose_uses_count({ count: formatNumber(purpose.uses) })}
      </Cell>
      <Cell align="right">
        <Money value={purpose.payable} />
      </Cell>
      <Cell align="right">
        {canToggle && (
          <Button variant="ghost" size="sm" onClick={() => onProposeStatus(purpose)}>
            {purpose.status === "active"
              ? m.purpose_action_deactivate()
              : m.purpose_action_reactivate()}
          </Button>
        )}
        {purpose.pending && (
          <span className="text-sm text-muted-foreground">{m.purpose_waiting_principal()}</span>
        )}
      </Cell>
    </tr>
  );
}
