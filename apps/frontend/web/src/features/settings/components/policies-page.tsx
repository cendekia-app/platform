import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import {
  CalendarBlankIcon,
  CalendarCheckIcon,
  ChatsCircleIcon,
  MoneyIcon,
  PercentIcon,
  StudentIcon,
  WalletIcon,
} from "@phosphor-icons/react";
import { parseAsStringLiteral, useQueryState } from "nuqs";
import { useState, type ReactNode } from "react";

import { isClientError } from "~/api/errors";
import { SettingsSplit } from "~/components/common/settings-split";
import { PageMessage } from "~/components/states/page-message";

import { usePolicies } from "../hooks/use-settings";
import { groups, policyGroup, type Group } from "../model/policy-text";
import type { Policy, PolicyChange, SettingsRepository } from "../model/settings-repository";
import { ChangeHistory } from "./change-history";
import { PendingChanges } from "./pending-changes";
import { PolicyGroupCard } from "./policy-group-card";
import { PolicySheet, type SheetTask } from "./policy-sheet";
import { WithdrawDialog } from "./withdraw-dialog";

const icons: Record<Group, ReactNode> = {
  close: <MoneyIcon aria-hidden />,
  deposit: <WalletIcon aria-hidden />,
  debit: <PercentIcon aria-hidden />,
  attendance: <CalendarCheckIcon aria-hidden />,
  messages: <ChatsCircleIcon aria-hidden />,
  student: <StudentIcon aria-hidden />,
  calendar: <CalendarBlankIcon aria-hidden />,
};

export interface PoliciesPageProps {
  canApprove?: boolean;
  canPropose?: boolean;
  /** Topics of flows this unit does not run yet, left out of the page. */
  hidden?: readonly Group[];
  /** The signed-in account, to tell the person which proposals are theirs. */
  accountId?: string;
}

const topic = parseAsStringLiteral(groups.map(({ key }) => key)).withDefault("close");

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
      <PageMessage>{description}</PageMessage>
    </Page>
  );
}

function Failed({ error, retry }: { error: Error; retry: () => void }) {
  return (
    <Page>
      <PageHeader title={m.nav_rules()} />
      {error instanceof ApiError && error.status === 403 ? (
        <PageMessage alert description={m.policy_forbidden()}>
          {m.policy_forbidden_title()}
        </PageMessage>
      ) : (
        <ErrorState onRetry={retry} />
      )}
    </Page>
  );
}

export function PoliciesPage({
  canApprove = false,
  canPropose = false,
  hidden,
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
  const listed = policies.data.filter(({ key }) => !hidden?.includes(policyGroup(key)));
  if (!listed.length) return <Notice description={m.policy_empty()} />;
  const me = accountId ?? settings.actor?.();
  return (
    <Rules
      key={unit}
      unit={unit}
      settings={settings}
      refresh={refresh}
      policies={listed}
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
  // In the URL, so a screen that depends on a topic can link straight to it.
  const [selected, setSelected] = useQueryState("topik", topic);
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
  const icon = icons[current.key];

  return (
    <Page>
      <PageHeader title={m.nav_rules()} />
      <Block>
        <div className="flex flex-col gap-4">
          {failure && (
            <p
              role="alert"
              className="rounded-xl bg-destructive-soft p-4 text-sm text-destructive-ink"
            >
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
            onChange={(key) => void setSelected(key)}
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
