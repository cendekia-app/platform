import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PlusIcon } from "@phosphor-icons/react";
import { useMemo, useState } from "react";

import { Money } from "~/components/dashboard/money";
import { PageMessage } from "~/components/states/page-message";

import { usePurposes } from "../hooks/use-purposes";
import {
  purposeFilter,
  type PurposeFilter,
  type PurposeStatus,
  type SavingsPurpose,
} from "../model/purpose-repository";
import { ChangePurposeDialog } from "./change-purpose-dialog";
import { ProposePurposeDialog } from "./propose-purpose-dialog";

const statusMeta: Record<PurposeStatus, { label: () => string; tone: BadgeTone }> = {
  active: { label: m.purpose_status_active, tone: "success" },
  proposed: { label: m.purpose_status_proposed, tone: "warning" },
  rejected: { label: m.purpose_status_rejected, tone: "danger" },
  deactivated: { label: m.purpose_status_deactivated, tone: "neutral" },
};

const pendingLabel = {
  activate: m.purpose_pending_activate,
  deactivate: m.purpose_pending_deactivate,
  reactivate: m.purpose_pending_reactivate,
} as const;

/**
 * Purposes (keperluan, spec 0013 FR-001 to FR-005): what a savings balance may be deducted for. The operator
 * proposes; the principal decides. A purpose is never deleted or renamed (BR-005).
 */
export function PurposesPage({ unit, canPropose }: { unit: string | null; canPropose: boolean }) {
  const [open, setOpen] = useState(false);
  // The dialog checks a new name against the list, so it opens only once the list is here.
  const ready = usePurposes(unit).data !== undefined;
  const propose = useMemo(
    () => (
      <Button variant="primary" disabled={!ready} onClick={() => setOpen(true)}>
        <PlusIcon aria-hidden />
        {m.purpose_propose_action()}
      </Button>
    ),
    [ready],
  );
  const headerAction = useMemo(() => <span className="max-sm:hidden">{propose}</span>, [propose]);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_purposes()}
        actions={unit && canPropose ? headerAction : undefined}
      />
      <Block>
        {unit ? (
          <Catalogue unit={unit} canPropose={canPropose} proposing={open} onProposing={setOpen} />
        ) : (
          <PageMessage>{m.purpose_pick_unit()}</PageMessage>
        )}
      </Block>
      {unit && canPropose && <ActionDock>{propose}</ActionDock>}
    </Page>
  );
}

function Catalogue({
  unit,
  canPropose,
  proposing,
  onProposing,
}: {
  unit: string;
  canPropose: boolean;
  proposing: boolean;
  onProposing: (open: boolean) => void;
}) {
  const purposes = usePurposes(unit);
  const [search, setSearch] = useState("");
  const [picked, setPicked] = useState<PurposeFilter | null>(null);
  const [changing, setChanging] = useState<SavingsPurpose | null>(null);

  if (purposes.isPending) {
    return (
      <SkeletonGroup>
        <Skeleton className="h-14" />
        <Skeleton className="h-16" />
        <Skeleton className="h-16" />
      </SkeletonGroup>
    );
  }
  if (purposes.isError && !purposes.data)
    return <ErrorState onRetry={() => void purposes.refetch()} />;

  const rows = purposes.data;
  const filter = picked ?? "active";
  const query = search.trim().toLowerCase();
  const shown = rows.filter(
    (row) => purposeFilter(row) === filter && row.name.toLowerCase().includes(query),
  );
  const status = {
    value: filter,
    onChange: setPicked,
    label: m.purpose_filter_label(),
    options: (
      [
        ["active", m.purpose_status_active()],
        ["waiting", m.purpose_filter_waiting()],
        ["closed", m.purpose_filter_closed()],
      ] as const
    ).map(([value, label]) => ({
      value,
      label,
      count: rows.filter((row) => purposeFilter(row) === value).length,
    })),
  };

  return (
    <>
      <Card className="@container">
        <Toolbar
          inset
          search={search}
          onSearch={setSearch}
          placeholder={m.purpose_search()}
          status={status}
        />
        {shown.length ? (
          <PurposeList
            rows={shown}
            showHeld={rows.some((row) => row.held !== null)}
            canPropose={canPropose}
            onChange={setChanging}
          />
        ) : (
          <EmptyState
            title={query ? m.purpose_search_none() : m.purpose_empty()}
            description={!query && filter === "active" ? m.purpose_empty_next() : undefined}
          />
        )}
      </Card>
      {proposing && (
        <ProposePurposeDialog
          unit={unit}
          existing={rows}
          onClose={() => onProposing(false)}
          onProposed={() => setPicked("waiting")}
        />
      )}
      {changing && (
        <ChangePurposeDialog
          key={changing.id}
          unit={unit}
          purpose={changing}
          onClose={() => setChanging(null)}
        />
      )}
    </>
  );
}

const columns =
  "@3xl:grid-cols-[minmax(0,2fr)_8rem_7rem_8rem_12rem] @3xl:data-[held=false]:grid-cols-[minmax(0,2fr)_8rem_7rem_12rem]";

function PurposeList({
  rows,
  showHeld,
  canPropose,
  onChange,
}: {
  rows: SavingsPurpose[];
  showHeld: boolean;
  canPropose: boolean;
  onChange: (purpose: SavingsPurpose) => void;
}) {
  return (
    <div className="pb-2">
      <div
        aria-hidden
        data-held={showHeld}
        className={`mx-2 hidden items-center gap-3 rounded-lg bg-muted/60 px-3 py-2 text-xs font-medium text-muted-foreground @3xl:grid ${columns}`}
      >
        <span>{m.purpose_col_name()}</span>
        <span className="text-right">{m.purpose_col_limit()}</span>
        <span className="text-right">{m.purpose_col_uses()}</span>
        {showHeld && <span className="text-right">{m.purpose_col_collected()}</span>}
        <span />
      </div>
      <ul className="divide-y">
        {rows.map((row) => (
          <li
            key={row.id}
            data-held={showHeld}
            className={`grid gap-3 px-4 py-3.5 text-sm @3xl:items-center @3xl:px-5 ${columns}`}
          >
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-2">
                <span className="font-medium text-foreground">{row.name}</span>
                <PurposeBadge purpose={row} />
              </div>
              {row.status === "rejected" && row.rejection && (
                <p className="mt-1 text-muted-foreground">{row.rejection}</p>
              )}
            </div>
            <dl className="grid grid-cols-3 gap-2 @3xl:contents">
              <Figure label={m.purpose_col_limit()}>
                {row.maxAmount === null ? m.purpose_no_limit() : <Money value={row.maxAmount} />}
              </Figure>
              <Figure label={m.purpose_col_uses()}>
                {m.purpose_uses_count({ count: formatNumber(row.uses) })}
              </Figure>
              {showHeld && (
                <Figure label={m.purpose_col_collected()}>
                  {row.held === null ? "-" : <Money value={row.held} />}
                </Figure>
              )}
            </dl>
            <PurposeStep purpose={row} canPropose={canPropose} onChange={onChange} />
          </li>
        ))}
      </ul>
    </div>
  );
}

function Figure({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="@3xl:text-right">
      <dt className="text-xs text-muted-foreground @3xl:sr-only">{label}</dt>
      <dd className="font-medium tabular">{children}</dd>
    </div>
  );
}

function PurposeBadge({ purpose }: { purpose: SavingsPurpose }) {
  if (purpose.pending) return <Badge tone="warning">{pendingLabel[purpose.pending]()}</Badge>;
  const meta = statusMeta[purpose.status];
  return <Badge tone={meta.tone}>{meta.label()}</Badge>;
}

/** What happens next: the principal's turn, or the change this person may ask for. */
function PurposeStep({
  purpose,
  canPropose,
  onChange,
}: {
  purpose: SavingsPurpose;
  canPropose: boolean;
  onChange: (purpose: SavingsPurpose) => void;
}) {
  if (purpose.pending)
    return <p className="text-muted-foreground @3xl:text-right">{m.purpose_waiting_principal()}</p>;
  if (!canPropose || purpose.status === "rejected") return <span className="hidden @3xl:block" />;
  return (
    <Button
      size="sm"
      className="justify-self-start @3xl:justify-self-end pointer-coarse:min-h-11"
      onClick={() => onChange(purpose)}
    >
      {purpose.status === "active" ? m.purpose_action_deactivate() : m.purpose_action_reactivate()}
    </Button>
  );
}
