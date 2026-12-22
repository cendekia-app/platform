import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { Tag } from "@cendekia/ui/components/tag";
import {
  BanknotesIcon,
  CheckIcon,
  ClockIcon,
  LockClosedIcon,
  ReceiptPercentIcon,
  WalletIcon,
} from "@heroicons/react/24/outline";
import { useState, type ReactNode } from "react";

import { isClientError } from "~/api/errors";
import { OptionRow, SettingsSplit } from "~/components/common/settings-split";
import { Block, Page, PageHeader } from "~/components/page/page";
import { ErrorState } from "~/components/states/error-state";

import { usePolicies } from "../hooks/use-settings";
import {
  groups,
  policyGroup,
  policyLabel,
  schoolDay,
  valueText,
  type Group,
} from "../model/policy-text";
import type { Policy, PolicyChange } from "../model/settings-repository";
import { PolicyDiff } from "./policy-diff";
import { PolicySheet, type SheetTask } from "./policy-sheet";

const icons: Record<Group, ReactNode> = {
  close: <BanknotesIcon />,
  deposit: <WalletIcon />,
  debit: <ReceiptPercentIcon />,
};

const statuses: Record<PolicyChange["status"], { tone: BadgeTone; label: () => string }> = {
  proposed: { tone: "warning", label: m.settings_pending },
  approved: { tone: "success", label: m.policy_status_approved },
  rejected: { tone: "neutral", label: m.policy_status_rejected },
  withdrawn: { tone: "neutral", label: m.policy_status_withdrawn },
  superseded: { tone: "neutral", label: m.policy_status_superseded },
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

export function PoliciesPage({
  canApprove = false,
  canPropose = false,
  accountId,
}: PoliciesPageProps) {
  const { unit, settings, policies, changes, names, refresh } = usePolicies(
    canApprove || canPropose,
  );
  const [selected, setSelected] = useState<Group>("close");
  const [task, setTask] = useState<SheetTask | null>(null);
  const [withdrawing, setWithdrawing] = useState<PolicyChange | null>(null);
  const [busy, setBusy] = useState("");
  const [failure, setFailure] = useState("");

  const error = policies.error ?? changes.error;
  if (!unit) {
    return (
      <Page>
        <PageHeader title={m.nav_rules()} />
        <EmptyState title={m.nav_rules()} description={m.policy_pick_unit()} />
      </Page>
    );
  }
  if (!error && (policies.isPending || changes.isPending)) return <Loading />;
  if (error && (!policies.data || !changes.data)) {
    return (
      <Page>
        <PageHeader title={m.nav_rules()} />
        {error instanceof ApiError && error.status === 403 ? (
          <EmptyState title={m.policy_forbidden_title()} description={m.policy_forbidden()} />
        ) : (
          <ErrorState
            onRetry={() => {
              void policies.refetch();
              void changes.refetch();
            }}
          />
        )}
      </Page>
    );
  }
  const rows = policies.data ?? [];
  const history = changes.data ?? [];
  if (!rows.length) {
    return (
      <Page>
        <PageHeader title={m.nav_rules()} />
        <EmptyState title={m.nav_rules()} description={m.policy_empty()} />
      </Page>
    );
  }

  const who = (id: string) =>
    id === accountId ? m.policy_you() : (names[id] ?? m.policy_someone());
  const pending = history.filter((c) => c.status === "proposed");
  const decided = history.filter((c) => c.status !== "proposed").slice(0, 10);
  const shown = groups.filter((g) => rows.some((p) => policyGroup(p.key) === g.key));
  const current = shown.find((g) => g.key === selected) ?? shown[0]!;

  async function decide(change: PolicyChange, action: "approve" | "withdraw") {
    setBusy(change.id);
    setFailure("");
    try {
      const result = await settings[action](unit!, change.id);
      setTask({
        kind: "done",
        title: action === "approve" ? m.policy_done_approved() : m.policy_done_withdrawn(),
        change: result,
      });
    } catch (e) {
      // Without an answer the reloaded list is the only truth; say so instead of guessing.
      setFailure(isClientError(e) ? e.title : m.policy_unknown_decision());
    } finally {
      await refresh();
      setBusy("");
    }
  }

  return (
    <Page>
      <PageHeader
        title={m.nav_rules()}
        meta={
          pending.length
            ? [
                <Badge key="waiting" tone="warning">
                  {m.settings_waiting({ count: pending.length })}
                </Badge>,
              ]
            : []
        }
      />
      <Block>
        <div className="flex flex-col gap-4">
          {failure && (
            <p role="alert" className="bg-danger-soft text-danger-ink rounded-xl p-4 text-sm">
              {failure}
            </p>
          )}
          {pending.length > 0 && (
            <Card>
              <CardHeader icon={<ClockIcon />} title={m.policy_waiting_title()} />
              <ul className="flex flex-col divide-y divide-border px-5 pb-2">
                {pending.map((c, index) => {
                  const mine = c.proposedBy === accountId;
                  return (
                    <li
                      key={c.id}
                      className="flex flex-col gap-3 py-4"
                      aria-label={policyLabel(c.key)}
                    >
                      <div>
                        <h3 className="text-sm font-semibold">{policyLabel(c.key)}</h3>
                        <p className="mt-0.5 text-sm text-muted-foreground">
                          {m.policy_proposed_by({
                            name: who(c.proposedBy),
                            date: schoolDay(c.effectiveFrom),
                          })}
                        </p>
                        <p className="text-sm break-words">
                          {m.policy_reason_line({ reason: c.reason })}
                        </p>
                      </div>
                      <PolicyDiff before={c.previousValue} after={c.value} />
                      <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-end">
                        <p className="text-sm text-warning-ink sm:mr-auto">
                          {canApprove && mine
                            ? m.policy_other_principal()
                            : canApprove
                              ? m.policy_your_turn()
                              : m.policy_waiting_principal()}
                        </p>
                        {mine && canPropose && (
                          <Button
                            className="pointer-coarse:min-h-11"
                            loading={busy === c.id}
                            onClick={() => setWithdrawing(c)}
                          >
                            {m.policy_withdraw()}
                          </Button>
                        )}
                        {canApprove && !mine && (
                          <>
                            <Button
                              className="pointer-coarse:min-h-11"
                              disabled={busy === c.id}
                              onClick={() => setTask({ kind: "reject", change: c })}
                            >
                              {m.policy_reject()}
                            </Button>
                            <Button
                              className="pointer-coarse:min-h-11"
                              variant={index === 0 ? "primary" : "secondary"}
                              loading={busy === c.id}
                              onClick={() => void decide(c, "approve")}
                            >
                              <CheckIcon />
                              {m.policy_approve()}
                            </Button>
                          </>
                        )}
                      </div>
                    </li>
                  );
                })}
              </ul>
            </Card>
          )}
          <SettingsSplit
            label={m.policy_topic()}
            value={current.key}
            onChange={setSelected}
            sections={shown.map((g) => {
              const inGroup = rows.filter((p) => policyGroup(p.key) === g.key);
              const waiting = inGroup.filter((p) => p.pendingChangeId).length;
              return {
                key: g.key,
                label: g.label(),
                icon: icons[g.key],
                sub: m.settings_count({ count: inGroup.length }),
                flag: waiting ? <Badge tone="warning">{waiting}</Badge> : undefined,
              };
            })}
          >
            <Card>
              <CardHeader icon={icons[current.key]} title={current.label()} />
              <ul className="flex flex-col divide-y divide-border px-5 pb-2">
                {rows
                  .filter((p) => policyGroup(p.key) === current.key)
                  .map((p) => (
                    <Row
                      key={p.key}
                      policy={p}
                      canPropose={canPropose}
                      onPropose={() => setTask({ kind: "propose", policy: p })}
                    />
                  ))}
              </ul>
            </Card>
          </SettingsSplit>
          {decided.length > 0 && (
            <Card>
              <CardHeader icon={<LockClosedIcon />} title={m.policy_history_title()} />
              <ul className="flex flex-col divide-y divide-border px-5 pb-2">
                {decided.map((c) => (
                  <OptionRow
                    key={c.id}
                    label={policyLabel(c.key)}
                    sub={m.policy_history_line({
                      value: valueText(c.value),
                      date: schoolDay(c.effectiveFrom),
                      name: who(c.proposedBy),
                    })}
                    control={
                      <Badge tone={statuses[c.status].tone}>{statuses[c.status].label()}</Badge>
                    }
                  />
                ))}
              </ul>
            </Card>
          )}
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
          done={(title, change) => setTask({ kind: "done", title, change })}
        />
      )}
      <AlertDialog
        open={withdrawing !== null}
        onOpenChange={(open) => !open && setWithdrawing(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{m.policy_withdraw_title()}</AlertDialogTitle>
            <AlertDialogDescription>
              {withdrawing && m.policy_withdraw_body({ name: policyLabel(withdrawing.key) })}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel asChild>
              <Button>{m.settings_cancel()}</Button>
            </AlertDialogCancel>
            <AlertDialogAction asChild>
              <Button
                variant="danger"
                onClick={() => withdrawing && void decide(withdrawing, "withdraw")}
              >
                {m.policy_withdraw()}
              </Button>
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Page>
  );
}

function Row({
  policy: p,
  canPropose,
  onPropose,
}: {
  policy: Policy;
  canPropose: boolean;
  onPropose: () => void;
}) {
  const since = p.isDefault
    ? m.policy_since_default()
    : m.settings_since({ date: schoolDay(p.effectiveFrom!) });
  const sub = p.pendingChangeId
    ? m.policy_waiting_principal()
    : p.upcoming
      ? m.policy_upcoming({
          value: valueText(p.upcoming.value),
          date: schoolDay(p.upcoming.effectiveFrom),
        })
      : since;
  return (
    <OptionRow
      label={policyLabel(p.key)}
      sub={sub}
      tone={p.pendingChangeId ? "pending" : undefined}
      value={
        <span className="flex items-center gap-2">
          {p.isDefault && <Tag>{m.settings_default()}</Tag>}
          {valueText(p.value)}
        </span>
      }
      control={
        canPropose && !p.pendingChangeId ? (
          <Button
            variant="ghost"
            className="pointer-coarse:min-h-11"
            aria-label={`${p.money ? m.settings_propose() : m.settings_edit()} ${policyLabel(p.key)}`}
            onClick={onPropose}
          >
            {p.money ? m.settings_propose() : m.settings_edit()}
          </Button>
        ) : undefined
      }
    />
  );
}
