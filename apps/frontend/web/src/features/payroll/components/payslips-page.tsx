import type { OwnPayslip } from "@cendekia/api-client/payroll";
import { formatDate, formatCalendarMonth, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { PrinterIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { BackTitle } from "~/components/page/back-title";
import { PickUnit } from "~/components/states/pick-unit";

import { keys, payApi } from "../hooks/pay-api";
import { PrintSlips } from "./payslip-paper";
import { SlipFacts } from "./slip-facts";

/** The reader's own payslips (spec 0046, FR-016). `slip` is the open month. */
export function PayslipsPage({ unit, name }: { unit: string | null; name: string }) {
  if (!unit) return <PickUnit title={m.nav_payslips()} />;
  return <Payslips key={unit} {...{ unit, name }} />;
}

function Payslips({ unit, name }: { unit: string; name: string }) {
  const [month, open] = useQueryState("slip", parseAsString.withOptions({ history: "push" }));
  const query = useQuery({
    queryKey: keys.mine(unit),
    queryFn: () => payApi.mine(unit),
    // Pay leaves memory with the screen.
    gcTime: 0,
  });
  const slips = query.data?.items ?? [];
  const opened = slips.find((one) => one.month === month);
  if (opened) return <Opened one={opened} {...{ unit, name }} onBack={() => void open(null)} />;
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.pay_slips()} />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data && slips.length === 0 ? (
                <EmptyState title={m.pay_slips_empty()} description={m.pay_slips_empty_hint()} />
              ) : undefined
            }
          >
            {() => (
              <DataList
                columns={[
                  { label: m.pay_period(), main: true },
                  { label: m.pay_paid_on(), width: "w-44", hide: "@xl" },
                  { label: m.pay_net(), width: "w-36", align: "right", strong: true },
                ]}
                rows={slips.map((one) => ({
                  key: one.runId,
                  onClick: () => void open(one.month),
                  cells: [
                    formatCalendarMonth(one.month),
                    formatDate(one.paidOn),
                    formatRupiah(one.slip.net),
                  ],
                }))}
              />
            )}
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}

function Opened({
  one,
  unit,
  name,
  onBack,
}: {
  one: OwnPayslip;
  unit: string;
  name: string;
  onBack: () => void;
}) {
  const [printing, print] = useState(false);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.pay_back_slips()} onBack={onBack}>
            {formatCalendarMonth(one.month)}
          </BackTitle>
        }
        actions={
          <Button variant="primary" onClick={() => print(true)}>
            <PrinterIcon aria-hidden />
            {m.pay_print()}
          </Button>
        }
      />
      <Block>
        <Card className="max-w-2xl">
          <CardBody>
            <SlipFacts slip={one.slip} />
          </CardBody>
        </Card>
      </Block>
      {printing && (
        <PrintSlips
          unit={unit}
          slips={[{ slip: one.slip, name, month: one.month, paidOn: one.paidOn }]}
          onDone={() => print(false)}
        />
      )}
    </Page>
  );
}
