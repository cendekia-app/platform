import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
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

import { DataList } from "~/components/common/data-list";
import { Block, Page, PageHeader } from "~/components/page/page";

import { CHILD_LEDGER, studentCardActions, useStudentCardState } from "../hooks/demo-family";
import type { CardLogEntry, CardStatus, StudentCard } from "../model/family-repository";
import { FamilyLiveGate } from "./family-live-gate";
import { SchoolCard } from "./school-card";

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

function freezeCard() {
  studentCardActions.update({ status: "Dibekukan" }, "membekukan kartu");
  toast.success("Kartu dibekukan", {
    description: "Kantin dan meja tabungan menolak kartu ini. Saldo tetap utuh.",
    action: {
      label: "Urungkan",
      onClick: () => studentCardActions.update({ status: "Aktif" }, "mengaktifkan kartu lagi"),
    },
  });
}

function unfreezeCard() {
  studentCardActions.update({ status: "Aktif" }, "mengaktifkan kartu lagi");
  toast.success("Kartu aktif lagi");
}

function cancelLostReport() {
  studentCardActions.update({ status: "Aktif" }, "membatalkan laporan hilang");
  toast.success("Laporan dibatalkan", { description: "Kartu bisa dipakai lagi." });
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
  const { card, log } = useStudentCardState(unitName);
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
    studentCardActions.update({ status: "Diblokir" }, "melaporkan kartu hilang");
    toast.success("Kartu diblokir", {
      description: "Operator sekolah dapat kabar untuk mencetak kartu baru.",
    });
  };

  return (
    <Page>
      <PageHeader title={m.nav_my_card()} />

      <Block className="grid gap-3 @5xl:grid-cols-12">
        <Card className="@5xl:col-span-7">
          <CardHeader icon={CARD_ICON} title="Kartu tabungan" actions={sideSwitch} />
          <div className="mx-4 grid flex-1 place-items-center rounded-xl bg-card-stage px-4 py-8 ring-hairline @md:py-12">
            <button
              type="button"
              onClick={() => setSide(side === "front" ? "back" : "front")}
              aria-label={side === "front" ? "Balik kartu ke kode bayar" : "Balik kartu ke depan"}
              className="w-full max-w-md rounded-2xl text-left outline-none focus-visible:shadow-focus"
            >
              <SchoolCard card={card} side={side} />
            </button>
          </div>
          <CardFooter actions>
            {card.status === "Diblokir" ? (
              <Button variant="ghost" onClick={cancelLostReport}>
                {m.family_card_cancel_report()}
              </Button>
            ) : (
              <>
                {card.status === "Aktif" ? (
                  <Button variant="secondary" onClick={freezeCard}>
                    {m.family_card_freeze()}
                  </Button>
                ) : (
                  <Button variant="primary" onClick={unfreezeCard}>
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
            title="Pemakaian kartu"
            description={`${CARD_USES.length} transaksi bulan ini`}
          />
          <DataList
            columns={[
              { label: "Tanggal", width: "w-28" },
              { label: "Jam", width: "w-14", hide: "@md" },
              { label: "Keterangan", main: true },
              { label: "Jumlah", width: "w-24", align: "right", strong: true },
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
          <DialogTitle>Laporkan kartu hilang?</DialogTitle>
          <DialogDescription>
            Kartu diblokir dan operator sekolah mencetak kartu baru. Saldo tetap utuh dan pindah ke
            kartu baru.
          </DialogDescription>
        </DialogHeader>
        <DialogBody>
          <p className="text-sm text-muted-foreground tabular">Nomor kartu {cardNumber}</p>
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
        <CardHeader icon={ID_ICON} title="Detail kartu" />
        <dl className="divide-y px-4 pb-2">
          <DetailRow label="Status">
            <Badge tone={STATUS_TONE[card.status]}>{card.status}</Badge>
          </DetailRow>
          <DetailRow label="Nomor kartu">{card.number}</DetailRow>
          <DetailRow label="Diterbitkan">{card.issued}</DetailRow>
          <DetailRow label="Berlaku sampai">{card.validUntil}</DetailRow>
          <DetailRow label="Batas jajan per hari">
            {formatRupiah(card.limit)}
            <Tag>diatur wali</Tag>
          </DetailRow>
          <DetailRow label="Dipakai di">
            {card.places.map((place) => (
              <Tag key={place}>{place}</Tag>
            ))}
          </DetailRow>
        </dl>
      </Card>
      <Card className="flex-1">
        <CardHeader icon={CLOCK_ICON} title="Riwayat kartu" />
        <ol className="flex flex-col px-4 pb-4">
          {log.map((entry) => (
            <li
              key={`${entry.who}-${entry.what}-${entry.at}`}
              className="flex items-baseline justify-between gap-4 border-b py-2.5 text-sm last:border-0"
            >
              <span className="min-w-0 text-foreground">
                {entry.who} {entry.what}
              </span>
              <span className="shrink-0 text-xs text-muted-foreground tabular">{entry.at}</span>
            </li>
          ))}
          <li className="flex items-baseline justify-between gap-4 py-2.5 text-sm">
            <span className="text-foreground">Kartu diterbitkan</span>
            <span className="shrink-0 text-xs text-muted-foreground">{card.issued}</span>
          </li>
        </ol>
      </Card>
    </div>
  );
}
