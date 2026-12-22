import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { BanknotesIcon, ReceiptPercentIcon, WalletIcon } from "@heroicons/react/24/outline";
import { useState, type ReactNode } from "react";

import { isClientError } from "~/api/errors";
import { SettingsSplit } from "~/components/common/settings-split";
import { Block, Page, PageHeader } from "~/components/page/page";
import { ErrorState } from "~/components/states/error-state";

import { usePolicies } from "../hooks/use-settings";
import { groups, policyGroup, type Group } from "../model/policy-text";
import type { Policy, PolicyChange, SettingsRepository } from "../model/settings-repository";
import { ChangeHistory } from "./change-history";
import { PendingChanges } from "./pending-changes";
import { PolicyGroupCard } from "./policy-group-card";
import { PolicySheet, type SheetTask } from "./policy-sheet";
import { WithdrawDialog } from "./withdraw-dialog";

const icons: Record<Group, ReactNode> = {
  close: <BanknotesIcon />,
  deposit: <WalletIcon />,
  debit: <ReceiptPercentIcon />,
};

export interface PoliciesPageProps {
  canApprove?: boolean;
  canPropose?: boolean;
  /** The signed-in account, to tell the person which proposals are theirs. */
  accountId?: string;
}

function Loading() {
  return (
    <Page>
      <PageHeader title={m.nav_rules()} />
      <Block>
        <output className="flex flex-col gap-4 @4xl:flex-row" aria-label={m.policy_loading()}>
          <Skeleton className="h-9 w-full @4xl:h-48 @4xl:w-72" />
          <Skeleton className="h-96 flex-1" />
        </output>
      </Block>
    </Page>
  );
}

function Notice({ description }: { description: string }) {
  return (
    <Page>
      <PageHeader title={m.nav_rules()} />
      <EmptyState title={m.nav_rules()} description={description} />
    </Page>
  );
}

function Failed({ error, retry }: { error: Error; retry: () => void }) {
  return (
    <Page>
      <PageHeader title={m.nav_rules()} />
      {error instanceof ApiError && error.status === 403 ? (
        <EmptyState title={m.policy_forbidden_title()} description={m.policy_forbidden()} />
      ) : (
        <ErrorState onRetry={retry} />
      )}
    </Page>
  );
}

export function PoliciesPage({
  canApprove = false,
  canPropose = false,
  accountId,
}: PoliciesPageProps) {
  const { unit, settings, policies, changes, names, refresh } = usePolicies(
    canApprove || canPropose,
  );
  if (!unit) return <Notice description={m.policy_pick_unit()} />;
  const error = policies.error ?? changes.error;
  if (!policies.data || !changes.data) {
    if (!error) return <Loading />;
    return (
      <Failed
        error={error}
        retry={() => {
          void policies.refetch();
          void changes.refetch();
        }}
      />
    );
  }
  if (!policies.data.length) return <Notice description={m.policy_empty()} />;
  const me = accountId ?? settings.actor?.();
  return (
    <Rules
      key={unit}
      unit={unit}
      settings={settings}
      refresh={refresh}
      policies={policies.data}
      changes={changes.data}
      me={me}
      who={(id) => (id === me ? m.policy_you() : (names[id] ?? m.policy_someone()))}
      canApprove={canApprove}
      canPropose={canPropose}
    />
  );
}

interface RulesProps {
  unit: string;
  settings: SettingsRepository;
  refresh: () => Promise<unknown>;
  policies: Policy[];
  changes: PolicyChange[];
  me?: string;
  who: (id: string) => string;
  canApprove: boolean;
  canPropose: boolean;
}

/** Approve and withdraw act at once, without a form; a sheet that is already open is left alone. */
function useDecisions(
  unit: string,
  settings: SettingsRepository,
  refresh: () => Promise<unknown>,
  setTask: (next: (open: SheetTask | null) => SheetTask | null) => void,
) {
  const [busy, setBusy] = useState("");
  const [failure, setFailure] = useState("");

  async function decide(change: PolicyChange, action: "approve" | "withdraw") {
    setBusy(change.id);
    setFailure("");
    try {
      const result = await settings[action](unit, change.id);
      const title = action === "approve" ? m.policy_done_approved() : m.policy_done_withdrawn();
      setTask((open) => open ?? { kind: "done", title, change: result });
    } catch (e) {
      // Without an answer the reloaded list is the only truth; say so instead of guessing.
      setFailure(isClientError(e) ? e.title : m.policy_unknown_decision());
    } finally {
      await refresh();
      setBusy("");
    }
  }

  return { busy, failure, decide };
}

function Rules({ unit, settings, refresh, policies, changes, me, who, ...can }: RulesProps) {
  const [selected, setSelected] = useState<Group>("close");
  const [task, setTask] = useState<SheetTask | null>(null);
  const [withdrawing, setWithdrawing] = useState<PolicyChange | null>(null);
  const { busy, failure, decide } = useDecisions(unit, settings, refresh, setTask);

  const pending = changes.filter((c) => c.status === "proposed");
  const decided = changes.filter((c) => c.status !== "proposed").slice(0, 10);
  const shown = groups.filter((g) => policies.some((p) => policyGroup(p.key) === g.key));
  const current = shown.find((g) => g.key === selected) ?? shown[0]!;
  const inGroup = (group: Group) => policies.filter((p) => policyGroup(p.key) === group);
  const sections = shown.map((g) => {
    const rows = inGroup(g.key);
    const waiting = rows.filter((p) => p.pendingChangeId).length;
    const flag = waiting ? <Badge tone="warning">{waiting}</Badge> : undefined;
    return {
      key: g.key,
      label: g.label(),
      icon: icons[g.key],
      sub: m.settings_count({ count: rows.length }),
      flag,
    };
  });
  const meta = pending.length
    ? [
        <Badge key="waiting" tone="warning">
          {m.settings_waiting({ count: pending.length })}
        </Badge>,
      ]
    : [];
  const icon = icons[current.key];

  return (
    <Page>
      <PageHeader title={m.nav_rules()} meta={meta} />
      <Block>
        <div className="flex flex-col gap-4">
          {failure && (
            <p role="alert" className="bg-danger-soft text-danger-ink rounded-xl p-4 text-sm">
              {failure}
            </p>
          )}
          {pending.length > 0 && (
            <PendingChanges
              changes={pending}
              me={me}
              who={who}
              busy={busy}
              onWithdraw={setWithdrawing}
              onReject={(change) => setTask({ kind: "reject", change })}
              onApprove={(change) => void decide(change, "approve")}
              {...can}
            />
          )}
          <SettingsSplit
            label={m.policy_topic()}
            value={current.key}
            onChange={setSelected}
            sections={sections}
          >
            <PolicyGroupCard
              icon={icon}
              title={current.label()}
              policies={inGroup(current.key)}
              canPropose={can.canPropose}
              onPropose={(policy) => setTask({ kind: "propose", policy })}
            />
          </SettingsSplit>
          {decided.length > 0 && <ChangeHistory changes={decided} who={who} />}
        </div>
      </Block>
      {task && (
        <PolicySheet
          key={task.kind}
          task={task}
          unit={unit}
          settings={settings}
          refresh={refresh}
          close={() => setTask(null)}
          // A request that outlives its sheet must not replace whatever is open by then.
          done={(title, change) =>
            setTask((open) => (open === task ? { kind: "done", title, change } : open))
          }
        />
      )}
      <WithdrawDialog
        change={withdrawing}
        cancel={() => setWithdrawing(null)}
        confirm={(change) => void decide(change, "withdraw")}
      />
    </Page>
  );
}
