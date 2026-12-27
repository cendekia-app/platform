import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Facts } from "@cendekia/ui/components/tag";
import { CheckIcon } from "@heroicons/react/20/solid";
import { DocumentTextIcon } from "@heroicons/react/24/outline";
import { useMemo } from "react";
import { toast } from "sonner";

import { Money } from "~/components/dashboard/money";
import { StatusWord } from "~/components/display/status-word";

import { demoFamilyData, useFamilyState } from "../hooks/demo-family";
import { FamilyLiveGate } from "./family-live-gate";

const DOC_ICON = <DocumentTextIcon />;

const PAST_INVOICES = [
  { title: m.portal_october_contribution(), meta: m.portal_paid_oct_8_via_qris(), amount: 150_000 },
  { title: m.portal_annual_activities(), meta: m.portal_paid_aug_20_via_bsi(), amount: 600_000 },
  {
    title: m.portal_first_semester_workbooks(),
    meta: m.portal_paid_july_15_in_cash(),
    amount: 120_000,
  },
] as const;

async function copyVa() {
  try {
    await navigator.clipboard.writeText("8808 0012 4021 0012");
  } catch {
    toast.error(m.portal_copy_error(), { description: "BNI 8808 0012 4021 0012" });
    return;
  }
  toast.success(m.portal_virtual_account_number_copied(), {
    description: "BNI 8808 0012 4021 0012",
  });
}

export function FamilyInvoicesPage() {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_bills()} />;
  }
  return <FamilyInvoicesView />;
}

export function FamilyInvoicesView() {
  const { paid, repo } = useFamilyState();

  const statusBadge = useMemo(
    () => <StatusWord>{paid ? m.portal_paid() : m.portal_waiting()}</StatusWord>,
    [paid],
  );

  return (
    <Page>
      <PageHeader title={m.nav_bills()} />
      <Block className="grid gap-3 @4xl:grid-cols-2">
        <Card>
          <CardHeader
            icon={DOC_ICON}
            title={m.portal_november_contribution()}
            description={m.portal_invoice_due({ name: demoFamilyData().child.name })}
            actions={statusBadge}
          />
          <CardBody>
            <Money value={150_000} size="xl" />
          </CardBody>
          <CardFooter actions>
            <Button
              variant="primary"
              disabled={paid}
              onClick={() => {
                repo.save({ paid: true });
                toast.success(m.portal_payment_received(), {
                  description: m.portal_receipt_sent_to_the_app(),
                });
              }}
            >
              {paid ? (
                <>
                  <CheckIcon aria-hidden />
                  {m.portal_paid()}
                </>
              ) : (
                m.family_pay_qris()
              )}
            </Button>
            <Button variant="ghost" onClick={() => void copyVa()}>
              {m.family_copy_va()}
            </Button>
          </CardFooter>
        </Card>

        <Card>
          <CardHeader title={m.portal_history()} />
          <ul className="flex flex-col divide-y divide-border px-5 pb-2">
            {PAST_INVOICES.map((invoice) => (
              <li key={invoice.title} className="flex items-center gap-3 py-2.5">
                <span className="min-w-0 flex-1 text-sm">
                  {invoice.title}
                  <span className="block text-xs text-muted-foreground">
                    <Facts>{invoice.meta}</Facts>
                  </span>
                </span>
                <Money value={invoice.amount} size="md" />
              </li>
            ))}
          </ul>
        </Card>
      </Block>
    </Page>
  );
}
