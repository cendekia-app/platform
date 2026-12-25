import {
  getConsoleCreditBalance,
  listConsoleCreditEntries,
  updateCreditAlert,
  type CreditBalance,
  type CreditEntry,
} from "@cendekia/api-client/billing";
import { formatDateTime, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { entryNames, serviceNames } from "@cendekia/ui/components/credit-wallet";
import { Field } from "@cendekia/ui/components/field";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Input } from "@cendekia/ui/components/input";
import { ListError } from "@cendekia/ui/components/list-state";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { Block } from "@cendekia/ui/components/page";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { ChevronDownIcon } from "@heroicons/react/20/solid";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { FormDialog } from "~/components/form-dialog";
import { RecordList } from "~/components/record-list";
import { TwoLine } from "~/components/two-line";
import { consoleError, matchOptions, ok, readOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { usePages } from "~/lib/use-pages";

import { DecisionSheet, integer } from "./common";
import { Reason, Transfer } from "./credit-forms";

type Step = "transfer" | "adjust" | "alert";

/** One foundation's prepaid credit: what is left, every change to it, and the ways to correct it. */
export function FoundationCredits({ id }: { id: string }) {
  const [step, setStep] = useState<Step>();
  const { nameOf } = useDirectory();
  const balance = useQuery({
    queryKey: ["billing", "balance", id],
    queryFn: () => ok(getConsoleCreditBalance(id, readOptions)),
  });
  const entries = usePages<CreditEntry>(["billing", "entries", id], (cursor) =>
    ok(listConsoleCreditEntries(id, { cursor }, readOptions)),
  );
  const close = () => setStep(undefined);
  if (balance.error)
    return (
      <Card>
        <ListError message={consoleError(balance.error)} onRetry={() => void balance.refetch()} />
      </Card>
    );
  return (
    <>
      <Block>
        {balance.data ? <Figures balance={balance.data} /> : <Skeleton className="h-36 w-full" />}
      </Block>
      <Block>
        <RecordList<CreditEntry>
          title={m.prepaid_history()}
          actions={
            <>
              <Menu>
                <MenuTrigger asChild>
                  <Button>
                    {m.console_manage()}
                    <ChevronDownIcon aria-hidden />
                  </Button>
                </MenuTrigger>
                <MenuContent align="end">
                  <MenuItem onSelect={() => setStep("adjust")}>{m.prepaid_adjustment()}</MenuItem>
                  <MenuItem disabled={!balance.data} onSelect={() => setStep("alert")}>
                    {m.console_credit_alert()}
                  </MenuItem>
                </MenuContent>
              </Menu>
              <Button variant="primary" onClick={() => setStep("transfer")}>
                {m.prepaid_direct()}
              </Button>
            </>
          }
          pages={entries}
          columns={[
            { label: m.prepaid_kind(), main: true },
            { label: m.console_time(), width: "w-40", hide: "@lg" },
            { label: m.console_amount(), width: "w-36", align: "right", strong: true },
          ]}
          row={(entry) => ({
            key: entry.id,
            cells: [
              <TwoLine
                key="kind"
                title={entryNames[entry.kind]()}
                note={[
                  entry.feature && serviceNames[entry.feature],
                  entry.unitId && nameOf(entry.unitId),
                  entry.reason,
                ]
                  .filter(Boolean)
                  .join(", ")}
              />,
              formatDateTime(new Date(entry.createdAt)),
              formatRupiah(entry.amount),
            ],
          })}
          empty={{ title: m.console_credits_none(), description: m.console_credits_none_next() }}
        />
      </Block>
      {step === "transfer" && (
        <DecisionSheet title={m.prepaid_direct()} description={nameOf(id)} onClose={close}>
          <Transfer foundation={id} />
        </DecisionSheet>
      )}
      {step === "adjust" && (
        <DecisionSheet title={m.prepaid_adjustment()} description={nameOf(id)} onClose={close}>
          <Reason foundation={id} />
        </DecisionSheet>
      )}
      {step === "alert" && balance.data && (
        <AlertForm foundation={id} balance={balance.data} onClose={close} />
      )}
    </>
  );
}

function Figures({ balance }: { balance: CreditBalance }) {
  return (
    <FigureStrip
      items={[
        {
          label: m.prepaid_available(),
          value: formatRupiah(balance.available),
          warn: balance.low,
        },
        { label: m.prepaid_reserved(), value: formatRupiah(balance.reserved) },
        { label: m.prepaid_threshold(), value: formatRupiah(balance.lowBalanceAlert) },
      ]}
    />
  );
}

function AlertForm({
  foundation,
  balance,
  onClose,
}: {
  foundation: string;
  balance: CreditBalance;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={m.console_credit_alert()}
      description={m.console_credit_alert_hint()}
      onClose={onClose}
      send={(form) =>
        updateCreditAlert(
          foundation,
          { lowBalanceAlert: integer(form, "lowBalanceAlert") },
          matchOptions(balance.version),
        )
      }
    >
      {(errors) => (
        <Field label={m.console_credit_alert_amount()} error={errors.lowBalanceAlert}>
          <Input
            name="lowBalanceAlert"
            required
            inputMode="numeric"
            pattern="[0-9.]{1,14}"
            title={m.console_whole_number()}
            defaultValue={balance.lowBalanceAlert}
          />
        </Field>
      )}
    </FormDialog>
  );
}
