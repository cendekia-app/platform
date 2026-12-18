import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { Facts } from "@cendekia/ui/components/tag";
import { CheckIcon } from "@heroicons/react/20/solid";
import { DocumentTextIcon } from "@heroicons/react/24/outline";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { Money } from "~/components/dashboard/money";
import { StatusWord } from "~/components/display/status-word";
import { Block, Page, PageHeader } from "~/components/page/page";

import { FamilyLiveGate } from "./family-live-gate";

const DOC_ICON = <DocumentTextIcon />;

const PAST_INVOICES = [
  { title: "Infak Oktober", meta: "Dibayar 8 Okt · QRIS", amount: 150_000 },
  { title: "Kegiatan tahunan", meta: "Dibayar 20 Agu · VA BSI", amount: 600_000 },
  { title: "Buku LKS ganjil", meta: "Dibayar 15 Jul · tunai", amount: 120_000 },
] as const;

function copyVa() {
  void navigator.clipboard?.writeText("8808 0012 4021 0012");
  toast.success("Nomor virtual account disalin", { description: "BNI 8808 0012 4021 0012" });
}

export function FamilyInvoicesPage() {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_bills()} />;
  }
  return <FamilyInvoicesView />;
}

export function FamilyInvoicesView() {
  const [paid, setPaid] = useState(false);

  const statusBadge = useMemo(() => <StatusWord>{paid ? "Lunas" : "Menunggu"}</StatusWord>, [paid]);

  return (
    <Page>
      <PageHeader title={m.nav_bills()} />
      <Block className="grid gap-3 @4xl:grid-cols-2">
        <Card>
          <CardHeader
            icon={DOC_ICON}
            title="Infak November"
            description="Raka Pratama · jatuh tempo Selasa, 10 Nov"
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
                setPaid(true);
                toast.success("Pembayaran diterima", {
                  description: "Kuitansi dikirim ke aplikasi.",
                });
              }}
            >
              {paid ? (
                <>
                  <CheckIcon aria-hidden />
                  Lunas
                </>
              ) : (
                m.family_pay_qris()
              )}
            </Button>
            <Button variant="ghost" onClick={copyVa}>
              {m.family_copy_va()}
            </Button>
          </CardFooter>
        </Card>

        <Card>
          <CardHeader title="Riwayat" />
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
