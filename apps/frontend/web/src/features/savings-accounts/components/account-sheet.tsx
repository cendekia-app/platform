import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { AreaTrend } from "@cendekia/ui/charts/area-trend";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { DetailHeader, FactGrid } from "@cendekia/ui/components/detail-header";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Cell, Table } from "@cendekia/ui/components/table";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@cendekia/ui/components/tabs";
import { Tag } from "@cendekia/ui/components/tag";
import { Textarea } from "@cendekia/ui/components/textarea";
import { Trail } from "@cendekia/ui/components/timeline-trail";
import { LockClosedIcon, LockOpenIcon, PrinterIcon, QrCodeIcon } from "@heroicons/react/20/solid";
import { useMemo, useState } from "react";

import {
  balanceTrend,
  type AccountMovement,
  type AccountRecord,
} from "../model/savings-accounts-repository";
import { AccountStatusBadge, formatSignedRupiah } from "./account-status-badge";
import { accountDate, movementLabels, printPassbooks } from "./passbook";

type SheetTab = "summary" | "history" | "card";

export function AccountSheet({
  account,
  history,
  canAct,
  onClose,
  onStatusChange,
}: {
  account: AccountRecord | null;
  history: readonly AccountMovement[];
  canAct: boolean;
  onClose: () => void;
  onStatusChange: (nis: string, nextStatus: "active" | "frozen", reason: string) => void;
}) {
  const [tab, setTab] = useState<SheetTab>("summary");
  const [dialogOpen, setDialogOpen] = useState(false);

  const handleOpenChange = (open: boolean) => {
    if (!open) {
      setTab("summary");
      setDialogOpen(false);
      onClose();
    }
  };

  const visual = useMemo(
    () => (account ? <Avatar aria-hidden="true" name={account.name} size="xl" /> : null),
    [account],
  );
  const badge = useMemo(
    () => (account ? <AccountStatusBadge status={account.status} /> : null),
    [account],
  );
  if (!account) {
    return <Sheet open={false} onOpenChange={handleOpenChange} />;
  }

  return (
    <Sheet open onOpenChange={handleOpenChange}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{m.savings_accounts_sheet_title()}</SheetTitle>
        </SheetHeader>
        <SheetBody className="@container flex flex-col gap-5">
          <DetailHeader
            visual={visual}
            title={account.name}
            status={badge}
            facts={
              <>
                <Tag>{account.nis}</Tag>
                <Tag>{m.savings_accounts_class_tag({ code: account.classCode })}</Tag>
              </>
            }
            figureLabel={m.savings_accounts_col_balance()}
            figure={formatRupiah(account.balance)}
          />

          <Tabs value={tab} onValueChange={(v) => setTab(v as SheetTab)}>
            <TabsList>
              <TabsTrigger value="summary">{m.savings_accounts_tab_summary()}</TabsTrigger>
              <TabsTrigger value="history">
                {m.savings_accounts_tab_history()} ({history.length})
              </TabsTrigger>
              <TabsTrigger value="card">{m.savings_accounts_tab_card()}</TabsTrigger>
            </TabsList>

            <TabsContent value="summary">
              <SummaryTab account={account} />
            </TabsContent>
            <TabsContent value="history">
              <HistoryTab history={history} />
            </TabsContent>
            <TabsContent value="card">
              <CardTab account={account} />
            </TabsContent>
          </Tabs>
        </SheetBody>
        <SheetFooter>
          {canAct &&
            account.status !== "closed" &&
            (account.status === "active" ? (
              <Button variant="danger" onClick={() => setDialogOpen(true)}>
                <LockClosedIcon />
                {m.savings_accounts_freeze()}
              </Button>
            ) : (
              <Button onClick={() => setDialogOpen(true)}>
                <LockOpenIcon />
                {m.savings_accounts_reopen()}
              </Button>
            ))}
          <Button
            variant="primary"
            className="sm:ml-auto"
            onClick={() => printPassbooks([account], () => history)}
          >
            <PrinterIcon />
            {m.savings_accounts_print_full()}
          </Button>
        </SheetFooter>
      </SheetContent>
      <FreezeDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        reopen={account.status === "frozen"}
        name={account.name}
        onConfirm={(reason) =>
          onStatusChange(account.nis, account.status === "frozen" ? "active" : "frozen", reason)
        }
      />
    </Sheet>
  );
}

function SummaryTab({ account }: { account: AccountRecord }) {
  return (
    <div className="flex flex-col gap-5">
      <AreaTrend
        height={180}
        data={balanceTrend(account)}
        series={[{ key: "saldo", name: m.savings_accounts_col_balance(), tone: "blue" }]}
        fromZero={false}
        format={formatRupiah}
      />
      <FactGrid
        items={[
          { label: m.savings_accounts_fact_spent(), value: formatRupiah(account.spent) },
          { label: m.savings_accounts_fact_last(), value: accountDate(account.last) },
          { label: m.savings_accounts_fact_canteen(), value: formatRupiah(account.canteenLimit) },
          {
            label: m.savings_accounts_fact_guardian(),
            value: m.savings_accounts_guardian_active(),
          },
        ]}
      />
      <section>
        <h3 className="mb-3 text-sm font-medium">{m.savings_accounts_trail_heading()}</h3>
        <Trail
          entries={[
            ...(account.events ?? []).map((event, index) => ({
              key: String(index),
              who: event.actor,
              what:
                event.status === "frozen"
                  ? m.savings_accounts_trail_frozen()
                  : m.savings_accounts_trail_reopened(),
              when: event.date ? accountDate(event.date) : m.savings_current_session(),
              note: event.reason,
              tone: event.status === "frozen" ? ("warning" as const) : ("success" as const),
            })),
            ...(account.opening
              ? [
                  {
                    key: "opened",
                    who: account.opening.actor,
                    what: m.savings_accounts_trail_opened(),
                    when: accountDate(account.opening.date),
                  },
                ]
              : []),
          ]}
        />
      </section>
    </div>
  );
}

function HistoryTab({ history }: { history: readonly AccountMovement[] }) {
  return (
    <Table
      minWidth="min-w-md"
      caption={m.savings_accounts_tab_history()}
      columns={[
        { label: m.savings_accounts_history_desc() },
        { label: m.savings_accounts_history_date() },
        { label: m.savings_accounts_history_amount(), align: "right" },
        { label: m.savings_accounts_history_status() },
      ]}
    >
      {history.map((item, idx) => {
        const labels = movementLabels(item);
        return (
          <tr key={`${item.day}-${item.at}-${String(idx)}`}>
            <Cell strong>{labels.title}</Cell>
            <Cell muted>{labels.date}</Cell>
            <Cell align="right" strong>
              {formatSignedRupiah(item.amount)}
            </Cell>
            <Cell>
              <Badge
                tone={
                  item.status === "credit" || item.status === "debit"
                    ? "success"
                    : item.status === "pending"
                      ? "warning"
                      : "neutral"
                }
              >
                {labels.status}
              </Badge>
            </Cell>
          </tr>
        );
      })}
    </Table>
  );
}

function CardTab({ account }: { account: AccountRecord }) {
  const blocked = account.status !== "active";
  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-center gap-4 rounded-lg bg-subtle p-4">
        <QrCodeIcon aria-hidden className="size-12 shrink-0" />
        <div className="min-w-0 flex-1">
          <div className="text-sm font-medium">{m.savings_accounts_card_title()}</div>
          {account.card && (
            <div className="mt-1 flex flex-wrap gap-1">
              <Tag>{m.savings_accounts_card_number({ number: account.card.number })}</Tag>
              <Tag>
                {m.savings_accounts_card_printed({ date: accountDate(account.card.printedOn) })}
              </Tag>
            </div>
          )}
        </div>
        <Badge tone={blocked ? "warning" : "success"}>
          {blocked ? m.savings_accounts_card_blocked() : m.savings_accounts_status_active()}
        </Badge>
      </div>
      <FactGrid
        items={[
          {
            label: m.savings_accounts_card_used_at(),
            value: m.savings_accounts_card_used_places(),
          },
          { label: m.savings_accounts_card_last_scan(), value: accountDate(account.last) },
        ]}
      />
    </div>
  );
}

function FreezeDialog({
  open,
  onOpenChange,
  reopen,
  name,
  onConfirm,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  reopen: boolean;
  name: string;
  onConfirm: (reason: string) => void;
}) {
  const [reason, setReason] = useState("");
  const valid = reason.trim().length >= 5;

  const submit = () => {
    if (!valid) return;
    onConfirm(reason.trim());
    setReason("");
    onOpenChange(false);
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>
            {reopen ? m.savings_accounts_reopen_title() : m.savings_accounts_freeze_title()}
          </DialogTitle>
          <DialogDescription>
            {reopen ? name : m.savings_accounts_freeze_desc({ name })}
          </DialogDescription>
        </DialogHeader>
        <DialogBody>
          <Field label={m.savings_accounts_reason_label()} hint={m.savings_accounts_reason_hint()}>
            <Textarea
              rows={3}
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              placeholder={
                reopen
                  ? m.savings_accounts_reason_reopen_ph()
                  : m.savings_accounts_reason_freeze_ph()
              }
            />
          </Field>
        </DialogBody>
        <DialogFooter>
          <Button variant="ghost" onClick={() => onOpenChange(false)}>
            {m.savings_accounts_cancel()}
          </Button>
          <Button variant={reopen ? "primary" : "danger"} disabled={!valid} onClick={submit}>
            {reopen ? m.savings_accounts_reopen() : m.savings_accounts_freeze()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
