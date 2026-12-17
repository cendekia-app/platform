import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Facts } from "@cendekia/ui/components/tag";
import {
  AdjustmentsHorizontalIcon,
  BanknotesIcon,
  DocumentTextIcon,
  InboxIcon,
  TagIcon,
} from "@heroicons/react/24/outline";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { Block, Page, PageHeader } from "~/components/page/page";

import { demoApprovals } from "../hooks/demo-approvals";
import type {
  ApprovalDecision,
  ApprovalItem,
  ApprovalRepository,
  ApprovalTab,
  DecisionRecord,
} from "../model/approval-repository";
import { DecisionCard } from "./decision-card";

function itemMeta(item: ApprovalItem): { title: string; description: string; summary: string } {
  if (item.tab === "payments") {
    return {
      title: `Bayar ${item.purpose.toLowerCase()} ke ${item.recipient}`,
      description: `${item.id} · dicatat ${item.proposer}, ${item.at}`,
      summary: `${item.id} · ${formatRupiah(item.amount)}`,
    };
  }
  if (item.tab === "purposes") {
    return {
      title: `${item.actionLabel}: ${item.name}`,
      description: `Diusulkan ${item.proposer}`,
      summary: item.name,
    };
  }
  if (item.tab === "documents") {
    return {
      title: item.title,
      description: `${item.templateName} · disusun ${item.proposer}, ${item.updated}`,
      summary: item.title,
    };
  }
  return {
    title: item.label,
    description: `${item.module} · diusulkan ${item.proposer}`,
    summary: item.label,
  };
}

function TabIcon({ tab }: { tab: ApprovalTab }) {
  if (tab === "payments") return <BanknotesIcon className="size-4.5" aria-hidden />;
  if (tab === "purposes") return <TagIcon className="size-4.5" aria-hidden />;
  if (tab === "documents") return <DocumentTextIcon className="size-4.5" aria-hidden />;
  return <AdjustmentsHorizontalIcon className="size-4.5" aria-hidden />;
}

type ApprovalsPageProps = {
  viewerName: string | null;
  canApprove: boolean;
};

/**
 * Principal's approval queue (spec 0013 FR-003, FR-022; 0010 UX-003): purpose payments, purpose
 * changes, policy changes, and documents. Rejecting requires a reason; proposers cannot approve their own.
 */
export function ApprovalsPage({ viewerName, canApprove }: ApprovalsPageProps) {
  const [repository] = useState<ApprovalRepository | null>(() =>
    import.meta.env.VITE_API_MOCK === "true" ? demoApprovals() : null,
  );

  if (!repository) {
    return (
      <Page>
        <PageHeader title={m.nav_approvals()} />
        <Block>
          <Card className="p-5 text-sm text-muted-foreground">{m.approvals_live()}</Card>
        </Block>
      </Page>
    );
  }

  return <ApprovalsInbox repository={repository} viewerName={viewerName} canApprove={canApprove} />;
}

export function ApprovalsInbox({
  repository,
  viewerName,
  canApprove,
}: {
  repository: ApprovalRepository;
  viewerName: string | null;
  canApprove: boolean;
}) {
  const [allItems] = useState(() => repository.list());
  const [decisions, setDecisions] = useState<Record<string, DecisionRecord>>(() =>
    repository.decisions(),
  );
  const [tab, setTab] = useState<ApprovalTab>("payments");
  const [pickedId, setPickedId] = useState<string | null>(null);

  const items = allItems.filter((item) => item.tab === tab);
  const current =
    items.find((item) => item.id === pickedId) ??
    items.find((item) => !decisions[item.id]) ??
    items[0];

  const paymentsWaiting = allItems.filter((i) => i.tab === "payments" && !decisions[i.id]).length;
  const purposesWaiting = allItems.filter((i) => i.tab === "purposes" && !decisions[i.id]).length;
  const policiesWaiting = allItems.filter((i) => i.tab === "policies" && !decisions[i.id]).length;
  const documentsWaiting = allItems.filter((i) => i.tab === "documents" && !decisions[i.id]).length;

  const tabSwitcher = useMemo(
    () => (
      <Segmented
        className="flex-wrap pointer-coarse:[&_button]:h-11"
        label={m.approvals_tabs_label()}
        value={tab}
        onChange={(nextTab) => {
          setTab(nextTab);
          setPickedId(null);
        }}
        options={[
          { value: "payments", label: m.approvals_tab_payments(), count: paymentsWaiting },
          { value: "purposes", label: m.approvals_tab_purposes(), count: purposesWaiting },
          { value: "policies", label: m.approvals_tab_policies(), count: policiesWaiting },
          { value: "documents", label: m.approvals_tab_documents(), count: documentsWaiting },
        ]}
      />
    ),
    [tab, paymentsWaiting, purposesWaiting, policiesWaiting, documentsWaiting],
  );

  const emptyIcon = useMemo(() => <InboxIcon />, []);

  const handleDecide = (item: ApprovalItem, decision: ApprovalDecision, reason?: string) => {
    setDecisions(repository.decide(item.id, decision, reason));
    const { summary } = itemMeta(item);
    if (decision === "approved") {
      toast.success(m.approvals_toast_approved(), { description: summary });
    } else {
      toast(m.approvals_toast_rejected(), {
        description: m.approvals_toast_rejected_desc({ what: summary }),
      });
    }
  };

  const waitingInTab = items.filter((item) => !decisions[item.id]).length;

  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_approvals()} actions={tabSwitcher} />
      <Block className="grid flex-1 gap-3 @4xl:grid-cols-[20rem_minmax(0,1fr)]">
        <QueuePanel
          items={items}
          waitingCount={waitingInTab}
          currentId={current?.id ?? null}
          decisions={decisions}
          onPick={setPickedId}
        />
        {current ? (
          <DecisionCard
            key={current.id}
            item={current}
            title={itemMeta(current).title}
            description={itemMeta(current).description}
            viewerName={viewerName}
            canApprove={canApprove}
            decided={decisions[current.id]}
            onDecide={(decision, reason) => handleDecide(current, decision, reason)}
          />
        ) : (
          <Card className="grid place-items-center">
            <EmptyState icon={emptyIcon} title={m.approvals_pick_empty()} />
          </Card>
        )}
      </Block>
    </Page>
  );
}

function QueuePanel({
  items,
  waitingCount,
  currentId,
  decisions,
  onPick,
}: {
  items: ApprovalItem[];
  waitingCount: number;
  currentId: string | null;
  decisions: Record<string, DecisionRecord>;
  onPick: (id: string) => void;
}) {
  const emptyIcon = useMemo(() => <InboxIcon />, []);

  return (
    <Card>
      <CardHeader
        title={m.approvals_queue_title()}
        description={m.approvals_queue_waiting({ count: waitingCount })}
      />
      {items.length ? (
        <ul className="flex flex-col gap-0.5 px-2 pt-2 pb-2">
          {items.map((item) => {
            const meta = itemMeta(item);
            const record = decisions[item.id];
            return (
              <li key={item.id}>
                <button
                  type="button"
                  onClick={() => onPick(item.id)}
                  aria-current={item.id === currentId ? "true" : undefined}
                  className="flex w-full items-start gap-3 rounded-lg px-3 py-2.5 text-left transition-colors outline-none hover:bg-muted focus-visible:shadow-focus aria-[current]:bg-subtle"
                >
                  <span className="mt-0.5 text-muted-foreground">
                    <TabIcon tab={item.tab} />
                  </span>
                  <span className="min-w-0 flex-1">
                    <span className="block truncate text-sm font-medium">{meta.title}</span>
                    <span className="block truncate text-xs text-muted-foreground">
                      <Facts>{meta.description}</Facts>
                    </span>
                  </span>
                  {record && (
                    <Badge tone={record.decision === "approved" ? "success" : "danger"}>
                      {record.decision === "approved"
                        ? m.approvals_badge_approved()
                        : m.approvals_badge_rejected()}
                    </Badge>
                  )}
                </button>
              </li>
            );
          })}
        </ul>
      ) : (
        <EmptyState icon={emptyIcon} title={m.approvals_queue_empty()} />
      )}
    </Card>
  );
}
