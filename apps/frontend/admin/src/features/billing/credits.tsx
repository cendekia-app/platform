import type { ConsoleTopUpRequest } from "@cendekia/api-client/billing";
import { formatDateTime, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { useState } from "react";

import { DetailSheet } from "~/components/detail-sheet";
import { FoundationField } from "~/components/record-fields";
import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { useDirectory } from "~/lib/directory";
import { usePendingTopUps } from "~/lib/use-top-ups";

import { DecisionSheet } from "./common";
import { Reason, Transfer } from "./credit-forms";
import { FoundationCredits } from "./foundation-credits";

/** Bank transfers waiting to be matched, and one foundation's balance when it is chosen. */
export function ConsoleCredits() {
  const { nameOf } = useDirectory();
  const pages = usePendingTopUps();
  const [now] = useState(() => Date.now());
  const [picked, setPicked] = useState<ConsoleTopUpRequest>();
  const [step, setStep] = useState<"verify" | "reject">();
  const [foundation, setFoundation] = useState("");
  const days = (since: string) => Math.max(0, Math.floor((now - Date.parse(since)) / 86_400_000));
  return (
    <Page>
      <PageHeader title={m.prepaid_credits()} />
      <Block>
        <RecordList<ConsoleTopUpRequest>
          title={m.prepaid_queue()}
          pages={pages}
          columns={[
            { label: m.console_foundation(), main: true },
            { label: m.console_requested(), width: "w-32", hide: "@2xl" },
            { label: m.console_amount(), width: "w-32", align: "right", strong: true },
          ]}
          row={(row) => ({
            key: row.id,
            onClick: () => setPicked(row),
            cells: [
              <TwoLine key="name" title={nameOf(row.foundationId)} note={row.reference} />,
              m.prepaid_age({ days: formatNumber(days(row.requestedAt)) }),
              formatRupiah(row.amount),
            ],
          })}
          empty={{
            title: m.console_top_ups_none(),
            description: m.console_top_ups_none_next(),
          }}
        />
      </Block>
      <Block className="max-w-md">
        <FoundationField value={foundation} onValueChange={setFoundation} />
      </Block>
      {foundation && <FoundationCredits key={foundation} id={foundation} />}
      {picked && (
        <DetailSheet
          title={picked.reference}
          onClose={() => setPicked(undefined)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setStep("reject")}>
                {m.prepaid_reject()}
              </Button>
              <Button variant="primary" onClick={() => setStep("verify")}>
                {m.prepaid_verify()}
              </Button>
            </>
          }
        >
          <FactGrid
            className="@lg:grid-cols-1"
            items={[
              { label: m.console_foundation(), value: nameOf(picked.foundationId) },
              { label: m.console_amount(), value: formatRupiah(picked.amount) },
              { label: m.console_requested(), value: formatDateTime(new Date(picked.requestedAt)) },
            ]}
          />
          {step && (
            <DecisionSheet
              title={step === "verify" ? m.prepaid_verify() : m.prepaid_reject()}
              description={`${nameOf(picked.foundationId)}, ${picked.reference}, ${formatRupiah(picked.amount)}`}
              onClose={() => setStep(undefined)}
            >
              {step === "verify" ? (
                <Transfer foundation={picked.foundationId} row={picked} />
              ) : (
                <Reason foundation={picked.foundationId} row={picked} />
              )}
            </DecisionSheet>
          )}
        </DetailSheet>
      )}
    </Page>
  );
}
