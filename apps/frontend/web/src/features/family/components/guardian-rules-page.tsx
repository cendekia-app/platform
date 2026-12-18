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
import { Switch } from "@cendekia/ui/components/switch";
import { cn } from "@cendekia/ui/lib/utils";
import {
  AdjustmentsHorizontalIcon,
  BellIcon,
  CreditCardIcon,
  ShoppingBagIcon,
} from "@heroicons/react/24/outline";
import { useMemo, useState, type ReactNode } from "react";
import { toast } from "sonner";

import { Block, Page } from "~/components/page/page";

import { demoFamilyData, studentCardActions, useStudentCardState } from "../hooks/demo-family";
import type { CardStatus, ChildProfile, StudentCard } from "../model/family-repository";
import { ChildHeader } from "./child-header";
import { FamilyLiveGate } from "./family-live-gate";
import { SchoolCard } from "./school-card";

const LIMIT_STEPS = [5_000, 10_000, 15_000];
const CARD_TONE: Record<CardStatus, BadgeTone> = {
  Aktif: "success",
  Dibekukan: "warning",
  Diblokir: "danger",
};

const SHOPPING_ICON = <ShoppingBagIcon />;
const BELL_ICON = <BellIcon />;
const CARD_ICON = <CreditCardIcon />;
const ADJUST_ICON = <AdjustmentsHorizontalIcon />;

function RuleRow({
  title,
  description,
  children,
}: {
  title: string;
  description?: string;
  children?: ReactNode;
}) {
  return (
    <div className="flex items-center justify-between gap-4 py-3">
      <div className="min-w-0 flex-1">
        <div className="text-sm font-medium text-foreground">{title}</div>
        {description && <div className="text-xs text-muted-foreground">{description}</div>}
      </div>
      {children}
    </div>
  );
}

/** What the guardian controls: the daily canteen limit, notifications, card status, and PIN rules. */
export function GuardianRulesPage({ unitName }: { unitName?: string | null }) {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_child_card()} />;
  }
  return <GuardianRulesView unitName={unitName} />;
}

export function GuardianRulesView({ unitName }: { unitName?: string | null }) {
  const { child } = demoFamilyData(unitName);
  const { card } = useStudentCardState(unitName);
  const [blockOpen, setBlockOpen] = useState(false);

  const confirmBlock = () => {
    setBlockOpen(false);
    studentCardActions.update({ status: "Diblokir" }, "memblokir kartu");
    toast.success("Kartu diblokir", {
      description: "Operator sekolah dapat kabar untuk cetak ulang.",
    });
  };

  return (
    <Page>
      <Block className="mb-2">
        <ChildHeader child={child} subtitle={m.family_rules_subtitle()} />
      </Block>
      <Block className="grid gap-3 @4xl:grid-cols-2">
        <GuardianCanteenStack child={child} initialLimit={card.limit} />
        <GuardianCardStack card={card} onRequestBlock={() => setBlockOpen(true)} />
      </Block>

      <Dialog open={blockOpen} onOpenChange={setBlockOpen}>
        <DialogContent size="sm">
          <DialogHeader>
            <DialogTitle>Blokir kartu Aisyah?</DialogTitle>
            <DialogDescription>
              Kartu tidak bisa dipakai di kantin dan meja tabungan sampai dicetak ulang. Saldo tetap
              utuh.
            </DialogDescription>
          </DialogHeader>
          <DialogBody>
            <p className="text-sm text-muted-foreground">Nomor kartu {card.number}.</p>
          </DialogBody>
          <DialogFooter>
            <Button variant="ghost" onClick={() => setBlockOpen(false)}>
              {m.family_cancel()}
            </Button>
            <Button variant="danger" onClick={confirmBlock}>
              {m.family_card_block()}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </Page>
  );
}

function GuardianCanteenStack({
  child,
  initialLimit,
}: {
  child: ChildProfile;
  initialLimit: number;
}) {
  const [limit, setLimit] = useState(initialLimit);
  const [canteen, setCanteen] = useState(true);
  const [lowAlert, setLowAlert] = useState(true);
  const [dailyAlert, setDailyAlert] = useState(false);

  const saveLimit = () => {
    studentCardActions.update({ limit }, `mengubah batas jajan ke ${formatRupiah(limit)}`);
    toast.success("Batas jajan disimpan", {
      description: `${formatRupiah(limit)} per hari, berlaku besok.`,
    });
  };

  return (
    <div className="flex flex-col gap-3">
      <Card>
        <CardHeader
          icon={SHOPPING_ICON}
          title="Jajan di kantin"
          description={`Batas sekolah ${formatRupiah(child.canteen.schoolLimit)} per hari`}
        />
        <div className="flex flex-col gap-4 p-4">
          <RuleRow
            title="Boleh bayar pakai kartu"
            description="Jika mati, Aisyah membayar tunai di kantin"
          >
            <Switch checked={canteen} onCheckedChange={setCanteen} aria-label="Kantin" />
          </RuleRow>
          <div className={cn("flex flex-col gap-2", !canteen && "opacity-50")}>
            <span className="text-sm text-foreground">Batas per hari</span>
            <div className="grid grid-cols-3 gap-2">
              {LIMIT_STEPS.map((amount) => (
                <button
                  key={amount}
                  type="button"
                  disabled={!canteen}
                  onClick={() => setLimit(amount)}
                  className={cn(
                    "rounded-lg py-2.5 text-sm tabular transition-colors",
                    limit === amount
                      ? "bg-card text-foreground shadow-focus"
                      : "bg-subtle text-muted-foreground ring-hairline hover:text-foreground",
                  )}
                >
                  {formatRupiah(amount)}
                </button>
              ))}
            </div>
            <span className="text-xs text-muted-foreground">
              Rata-rata Aisyah jajan Rp 6.000 per hari bulan ini.
            </span>
          </div>
        </div>
        <CardFooter actions>
          <Button variant="primary" className="ml-auto" onClick={saveLimit}>
            {m.family_card_save_limit()}
          </Button>
        </CardFooter>
      </Card>

      <Card className="flex-1">
        <CardHeader icon={BELL_ICON} title="Kabar untuk saya" />
        <div className="divide-y px-4">
          <RuleRow title="Saldo di bawah Rp 25.000" description="Lewat WhatsApp">
            <Switch checked={lowAlert} onCheckedChange={setLowAlert} aria-label="Saldo menipis" />
          </RuleRow>
          <RuleRow
            title="Setiap transaksi kantin"
            description="Bisa ramai, 1 sampai 2 pesan per hari"
          >
            <Switch
              checked={dailyAlert}
              onCheckedChange={setDailyAlert}
              aria-label="Transaksi kantin"
            />
          </RuleRow>
        </div>
      </Card>
    </div>
  );
}

function GuardianCardStack({
  card,
  onRequestBlock,
}: {
  card: StudentCard;
  onRequestBlock: () => void;
}) {
  const cardStatusBadge = useMemo(
    () => <Badge tone={CARD_TONE[card.status]}>{card.status}</Badge>,
    [card.status],
  );

  return (
    <div className="flex flex-col gap-3">
      <Card>
        <CardHeader icon={CARD_ICON} title="Kartu Aisyah" actions={cardStatusBadge} />
        <div className="flex flex-col items-center gap-3 p-4">
          <SchoolCard card={card} side="front" className="max-w-xs" />
          <span className="text-center text-xs text-muted-foreground">
            Kartu hilang? Blokir dulu supaya saldo aman, lalu minta cetak ulang ke operator sekolah.
          </span>
        </div>
        <CardFooter actions>
          {card.status === "Aktif" && (
            <Button variant="secondary" className="ml-auto" onClick={onRequestBlock}>
              {m.family_card_block()}
            </Button>
          )}
          {card.status === "Dibekukan" && (
            <Button
              variant="secondary"
              className="ml-auto"
              onClick={() =>
                studentCardActions.update({ status: "Aktif" }, "mengaktifkan kartu lagi")
              }
            >
              {m.family_card_unfreeze()}
            </Button>
          )}
          {card.status === "Diblokir" && (
            <span className="ml-auto text-sm text-muted-foreground">
              {m.family_card_waiting_reprint()}
            </span>
          )}
        </CardFooter>
      </Card>

      <Card className="flex-1">
        <CardHeader icon={ADJUST_ICON} title="Persetujuan potongan" />
        <div className="divide-y px-4">
          <RuleRow
            title="Setiap potongan perlu PIN Anda"
            description="Iuran, seragam, buku, dan kegiatan. Setujui atau tolak di meja tabungan sekolah."
          >
            <Switch checked disabled aria-label="Persetujuan potongan" />
          </RuleRow>
          <RuleRow title="Lupa PIN" description="Atur ulang PIN hanya di sekolah dengan petugas." />
        </div>
      </Card>
    </div>
  );
}
