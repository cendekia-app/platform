import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { Block, Page } from "@cendekia/ui/components/page";
import { CalendarDaysIcon, ClockIcon, InboxIcon } from "@heroicons/react/24/outline";

import { demoFamilyData } from "../hooks/demo-family";
import { openChargesTotal, type ChildChargeState } from "../model/family-repository";
import { ChildHeader } from "./child-header";
import { FamilyLiveGate } from "./family-live-gate";
import { categoryLabel } from "./transaction-labels";

const CALENDAR_ICON = <CalendarDaysIcon />;
const INBOX_ICON = <InboxIcon />;
const CLOCK_ICON = <ClockIcon />;

const CHARGE_STATE: Record<ChildChargeState, { label: string; tone: BadgeTone }> = {
  approve: { label: m.portal_awaiting_your_pin(), tone: "warning" },
  auto: { label: m.portal_approved(), tone: "info" },
  done: { label: m.portal_deducted(), tone: "success" },
  declined: { label: m.portal_declined(), tone: "neutral" },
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
            title={m.portal_upcoming_deductions()}
            description={
              open.some((charge) => charge.state === "approve")
                ? m.portal_guardian_pin_required_at_the()
                : m.portal_count_bills({ count: open.length })
            }
          />
          <DataList
            columns={[
              { label: m.portal_bills(), main: true },
              { label: m.portal_date(), width: "w-20", hide: "@lg" },
              { label: m.portal_status(), width: "w-32", hide: "@md" },
              { label: m.portal_amount(), width: "w-24", align: "right", strong: true },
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
            <span>{m.portal_total()}</span>
            <span className="ml-auto font-medium text-foreground tabular">
              {formatRupiah(total)}
            </span>
          </CardFooter>
        </Card>

        <Card className="@5xl:col-span-4">
          <CardHeader icon={INBOX_ICON} title={m.portal_after_deductions()} />
          <div className="flex flex-1 flex-col gap-4 p-4">
            <div className="flex flex-col gap-1">
              <span className="text-2xl font-semibold text-foreground tabular">
                {formatRupiah(child.balance - total)}
              </span>
              <span className="text-sm text-muted-foreground">
                {m.portal_remaining_balance_before_canteen_spending()}
              </span>
            </div>
            <dl className="mt-auto flex flex-col divide-y text-sm">
              <div className="flex items-center justify-between py-2">
                <dt className="text-muted-foreground">{m.portal_current_balance()}</dt>
                <dd className="tabular">{formatRupiah(child.balance)}</dd>
              </div>
              <div className="flex items-center justify-between py-2">
                <dt className="text-muted-foreground">{m.portal_upcoming_deductions()}</dt>
                <dd className="tabular">{formatRupiah(total)}</dd>
              </div>
              <div className="flex items-center justify-between py-2 font-medium">
                <dt>{m.portal_remaining()}</dt>
                <dd className="tabular">{formatRupiah(child.balance - total)}</dd>
              </div>
            </dl>
          </div>
        </Card>

        <Card className="@5xl:col-span-12">
          <CardHeader icon={CLOCK_ICON} title={m.portal_previous()} />
          <DataList
            columns={[
              { label: m.portal_bills(), main: true },
              { label: m.portal_type(), width: "w-36", hide: "@2xl" },
              { label: m.portal_date(), width: "w-20", hide: "@lg" },
              { label: m.portal_status(), width: "w-28", hide: "@md" },
              { label: m.portal_amount(), width: "w-24", align: "right", strong: true },
            ]}
            rows={past.map((charge) => ({
              key: charge.id,
              cells: [
                <span key="t" className="truncate" title={charge.note}>
                  {charge.title}
                </span>,
                categoryLabel(charge.category),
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
