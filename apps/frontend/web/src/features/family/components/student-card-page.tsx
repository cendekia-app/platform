import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Tag } from "@cendekia/ui/components/tag";
import {
  ClockIcon,
  CreditCardIcon,
  IdentificationIcon,
  ReceiptRefundIcon,
} from "@heroicons/react/24/outline";
import { useMemo, useState, type ReactNode } from "react";
import { toast } from "sonner";

import { CHILD_LEDGER, useFamilyState } from "../hooks/demo-family";
import type {
  FamilyRepository,
  CardLogEntry,
  CardStatus,
  StudentCard,
} from "../model/family-repository";
import { FamilyLiveGate } from "./family-live-gate";
import { SchoolCard, cardStatusLabel } from "./school-card";

const STATUS_TONE: Record<CardStatus, BadgeTone> = {
  Aktif: "success",
  Dibekukan: "warning",
  Diblokir: "danger",
};

const CARD_ICON = <CreditCardIcon />;
const ID_ICON = <IdentificationIcon />;
const CLOCK_ICON = <ClockIcon />;
const RECEIPT_ICON = <ReceiptRefundIcon />;

const CARD_USES = CHILD_LEDGER.filter(
  (tx) => tx.category === "Kantin" || tx.title.includes("meja tabungan"),
);

function freezeCard(repo: FamilyRepository) {
  const id = repo.update({ status: "Dibekukan" }, m.portal_froze_the_card());
  toast.success(m.portal_card_frozen(), {
    description: m.portal_freeze_hint(),
    action: {
      label: m.portal_undo(),
      onClick: () => repo.undoFreeze(id),
    },
  });
}

function unfreezeCard(repo: FamilyRepository) {
  repo.update({ status: "Aktif" }, m.portal_reactivated_the_card());
  toast.success(m.portal_card_reactivated());
}

function cancelLostReport(repo: FamilyRepository) {
  repo.update({ status: "Aktif" }, m.portal_cancelled_the_loss_report());
  toast.success(m.portal_report_cancelled(), { description: m.portal_usable_again() });
}

function DetailRow({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex min-h-11 items-center justify-between gap-4 py-2">
      <dt className="text-sm text-muted-foreground">{label}</dt>
      <dd className="flex min-w-0 flex-wrap items-center justify-end gap-1.5 text-right text-sm font-medium text-foreground tabular">
        {children}
      </dd>
    </div>
  );
}

/** The student's savings card: the card itself, its payment code, and freeze/lost controls. */
export function StudentCardPage({ unitName }: { unitName?: string | null }) {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_my_card()} />;
  }
  return <StudentCardDesk unitName={unitName} />;
}

export function StudentCardDesk({ unitName }: { unitName?: string | null }) {
  const { card, log, repo } = useFamilyState(unitName);
  const [side, setSide] = useState<"front" | "back">("front");
  const [reportOpen, setReportOpen] = useState(false);

  const sideSwitch = useMemo(
    () => (
      <Segmented
        size="xs"
        value={side}
        onChange={setSide}
        options={[
          { value: "front", label: m.family_card_front() },
          { value: "back", label: m.family_card_back() },
        ]}
      />
    ),
    [side],
  );

  const blockCard = () => {
    setReportOpen(false);
    repo.update({ status: "Diblokir" }, m.portal_reported_the_card_lost());
    toast.success(m.portal_card_blocked(), {
      description: m.portal_replacement_notice(),
    });
  };

  return (
    <Page>
      <PageHeader title={m.nav_my_card()} />

      <Block className="grid gap-3 @5xl:grid-cols-12">
        <Card className="@5xl:col-span-7">
          <CardHeader icon={CARD_ICON} title={m.portal_savings_card()} actions={sideSwitch} />
          <div className="mx-4 grid flex-1 place-items-center rounded-xl bg-card-stage px-4 py-8 ring-hairline @md:py-12">
            <button
              type="button"
              onClick={() => setSide(side === "front" ? "back" : "front")}
              aria-label={
                side === "front" ? m.portal_flip_to_payment_code() : m.portal_flip_to_front()
              }
              className="w-full max-w-md rounded-2xl text-left outline-none focus-visible:shadow-focus"
            >
              <SchoolCard card={card} side={side} />
            </button>
          </div>
          <CardFooter actions>
            {card.status === "Diblokir" ? (
              <Button variant="ghost" onClick={() => cancelLostReport(repo)}>
                {m.family_card_cancel_report()}
              </Button>
            ) : (
              <>
                {card.status === "Aktif" ? (
                  <Button variant="secondary" onClick={() => freezeCard(repo)}>
                    {m.family_card_freeze()}
                  </Button>
                ) : (
                  <Button variant="primary" onClick={() => unfreezeCard(repo)}>
                    {m.family_card_unfreeze()}
                  </Button>
                )}
                <Button variant="danger" onClick={() => setReportOpen(true)}>
                  {m.family_card_report_lost()}
                </Button>
              </>
            )}
          </CardFooter>
        </Card>

        <StudentCardDetailsColumn card={card} log={log} />
      </Block>

      <Block>
        <Card>
          <CardHeader
            icon={RECEIPT_ICON}
            title={m.portal_card_use()}
            description={m.portal_uses({ count: CARD_USES.length })}
          />
          <DataList
            columns={[
              { label: m.portal_date(), width: "w-28" },
              { label: m.portal_time(), width: "w-14", hide: "@md" },
              { label: m.portal_details(), main: true },
              { label: m.portal_amount(), width: "w-24", align: "right", strong: true },
            ]}
            rows={CARD_USES.map((tx) => ({
              key: `${tx.day}-${tx.at}`,
              cells: [
                tx.day.replace(/^\w+, /, ""),
                tx.at,
                tx.title,
                formatRupiah(Math.abs(tx.amount)),
              ],
            }))}
          />
        </Card>
      </Block>

      <ReportLostDialog
        open={reportOpen}
        cardNumber={card.number}
        onOpenChange={setReportOpen}
        onConfirm={blockCard}
      />
    </Page>
  );
}

function ReportLostDialog({
  open,
  cardNumber,
  onOpenChange,
  onConfirm,
}: {
  open: boolean;
  cardNumber: string;
  onOpenChange: (open: boolean) => void;
  onConfirm: () => void;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="sm">
        <DialogHeader>
          <DialogTitle>{m.portal_report_a_lost_card()}</DialogTitle>
          <DialogDescription>{m.portal_lost_hint()}</DialogDescription>
        </DialogHeader>
        <DialogBody>
          <p className="text-sm text-muted-foreground tabular">
            {m.portal_card_number()} {cardNumber}
          </p>
        </DialogBody>
        <DialogFooter>
          <Button variant="ghost" onClick={() => onOpenChange(false)}>
            {m.family_cancel()}
          </Button>
          <Button variant="danger" onClick={onConfirm}>
            {m.family_card_block()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function StudentCardDetailsColumn({
  card,
  log,
}: {
  card: StudentCard;
  log: readonly CardLogEntry[];
}) {
  return (
    <div className="flex flex-col gap-3 @5xl:col-span-5">
      <Card>
        <CardHeader icon={ID_ICON} title={m.portal_card_details()} />
        <dl className="divide-y px-4 pb-2">
          <DetailRow label={m.portal_status()}>
            <Badge tone={STATUS_TONE[card.status]}>{cardStatusLabel(card.status)}</Badge>
          </DetailRow>
          <DetailRow label={m.portal_card_number()}>{card.number}</DetailRow>
          <DetailRow label={m.portal_issued()}>{card.issued}</DetailRow>
          <DetailRow label={m.portal_expires()}>{card.validUntil}</DetailRow>
          <DetailRow label={m.portal_daily_spending_limit()}>
            {formatRupiah(card.limit)}
            <Tag>{m.portal_set_by_guardian()}</Tag>
          </DetailRow>
          <DetailRow label={m.portal_accepted_at()}>
            {card.places
              .filter((place) => card.canteenAllowed || place !== m.portal_canteen())
              .map((place) => (
                <Tag key={place}>{place}</Tag>
              ))}
          </DetailRow>
        </dl>
      </Card>
      <Card className="flex-1">
        <CardHeader icon={CLOCK_ICON} title={m.portal_card_history()} />
        <ol className="flex flex-col px-4 pb-4">
          {log.map((entry) => (
            <li
              key={entry.id}
              className="flex items-baseline justify-between gap-4 border-b py-2.5 text-sm last:border-0"
            >
              <span className="min-w-0 text-foreground">
                {entry.who} {entry.what}
              </span>
              <span className="shrink-0 text-xs text-muted-foreground tabular">{entry.at}</span>
            </li>
          ))}
          <li className="flex items-baseline justify-between gap-4 py-2.5 text-sm">
            <span className="text-foreground">{m.portal_card_issued()}</span>
            <span className="shrink-0 text-xs text-muted-foreground">{card.issued}</span>
          </li>
        </ol>
      </Card>
    </div>
  );
}
