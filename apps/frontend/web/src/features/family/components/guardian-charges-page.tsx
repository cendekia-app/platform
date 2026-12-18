import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { CalendarDaysIcon, ClockIcon, InboxIcon } from "@heroicons/react/24/outline";

import { DataList } from "~/components/common/data-list";
import { Block, Page } from "~/components/page/page";

import { demoFamilyData } from "../hooks/demo-family";
import { openChargesTotal, type ChildChargeState } from "../model/family-repository";
import { ChildHeader } from "./child-header";
import { FamilyLiveGate } from "./family-live-gate";

const CALENDAR_ICON = <CalendarDaysIcon />;
const INBOX_ICON = <InboxIcon />;
const CLOCK_ICON = <ClockIcon />;

const CHARGE_STATE: Record<ChildChargeState, { label: string; tone: BadgeTone }> = {
  approve: { label: "Menunggu PIN Anda", tone: "warning" },
  auto: { label: "Disetujui", tone: "info" },
  done: { label: "Terpotong", tone: "success" },
  declined: { label: "Ditolak", tone: "neutral" },
};

/** Deduction requests for the child; guardian decides at the school desk with their PIN. */
export function GuardianChargesPage({ unitName }: { unitName?: string | null }) {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_deductions()} />;
  }
  return <GuardianChargesView unitName={unitName} />;
}

export function GuardianChargesView({ unitName }: { unitName?: string | null }) {
  const { child, charges } = demoFamilyData(unitName);
  const open = charges.filter((charge) => charge.state === "approve" || charge.state === "auto");
  const past = charges.filter((charge) => charge.state === "done" || charge.state === "declined");
  const total = openChargesTotal(charges);

  return (
    <Page>
      <Block className="mb-2">
        <ChildHeader child={child} subtitle={m.family_charges_subtitle()} />
      </Block>
      <Block className="grid gap-3 @5xl:grid-cols-12">
        <Card className="@5xl:col-span-8">
          <CardHeader
            icon={CALENDAR_ICON}
            title="Akan dipotong"
            description={
              open.some((charge) => charge.state === "approve")
                ? "Perlu PIN wali di meja tabungan"
                : `${open.length} tagihan`
            }
          />
          <DataList
            columns={[
              { label: "Tagihan", main: true },
              { label: "Tanggal", width: "w-20", hide: "@lg" },
              { label: "Status", width: "w-32", hide: "@md" },
              { label: "Jumlah", width: "w-24", align: "right", strong: true },
            ]}
            rows={open.map((charge) => ({
              key: charge.id,
              cells: [
                <span key="t" className="truncate" title={charge.note}>
                  {charge.title}
                </span>,
                charge.date.split(" ").slice(1).join(" "),
                <Badge key="b" tone={CHARGE_STATE[charge.state].tone}>
                  {CHARGE_STATE[charge.state].label}
                </Badge>,
                formatRupiah(charge.amount),
              ],
            }))}
          />
          <CardFooter>
            <span>Total</span>
            <span className="ml-auto font-medium text-foreground tabular">
              {formatRupiah(total)}
            </span>
          </CardFooter>
        </Card>

        <Card className="@5xl:col-span-4">
          <CardHeader icon={INBOX_ICON} title="Setelah dipotong" />
          <div className="flex flex-1 flex-col gap-4 p-4">
            <div className="flex flex-col gap-1">
              <span className="text-2xl font-semibold text-foreground tabular">
                {formatRupiah(child.balance - total)}
              </span>
              <span className="text-sm text-muted-foreground">
                Sisa saldo, sebelum jajan kantin
              </span>
            </div>
            <dl className="mt-auto flex flex-col divide-y text-sm">
              <div className="flex items-center justify-between py-2">
                <dt className="text-muted-foreground">Saldo sekarang</dt>
                <dd className="tabular">{formatRupiah(child.balance)}</dd>
              </div>
              <div className="flex items-center justify-between py-2">
                <dt className="text-muted-foreground">Akan dipotong</dt>
                <dd className="tabular">{formatRupiah(total)}</dd>
              </div>
              <div className="flex items-center justify-between py-2 font-medium">
                <dt>Sisa</dt>
                <dd className="tabular">{formatRupiah(child.balance - total)}</dd>
              </div>
            </dl>
          </div>
        </Card>

        <Card className="@5xl:col-span-12">
          <CardHeader icon={CLOCK_ICON} title="Sebelumnya" />
          <DataList
            columns={[
              { label: "Tagihan", main: true },
              { label: "Jenis", width: "w-36", hide: "@2xl" },
              { label: "Tanggal", width: "w-20", hide: "@lg" },
              { label: "Status", width: "w-28", hide: "@md" },
              { label: "Jumlah", width: "w-24", align: "right", strong: true },
            ]}
            rows={past.map((charge) => ({
              key: charge.id,
              cells: [
                <span key="t" className="truncate" title={charge.note}>
                  {charge.title}
                </span>,
                charge.category,
                charge.date.split(" ").slice(1).join(" "),
                <Badge key="b" tone={CHARGE_STATE[charge.state].tone}>
                  {CHARGE_STATE[charge.state].label}
                </Badge>,
                formatRupiah(charge.amount),
              ],
            }))}
          />
        </Card>
      </Block>
    </Page>
  );
}
