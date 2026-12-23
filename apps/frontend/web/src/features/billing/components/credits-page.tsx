import { ApiError } from "@cendekia/api-client";
import { CreateTopUpRequestBody } from "@cendekia/contracts/billing";
import { formatIsoDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { ConfirmedForm } from "@cendekia/ui/components/confirmed-form";
import {
  ReadState,
  serviceNames,
  unitNames,
  WalletBalance,
} from "@cendekia/ui/components/credit-wallet";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { Page, PageHeader } from "~/components/page/page";
import { PageMessage } from "~/components/states/page-message";
import { asRupiah, rupiahNumber } from "~/lib/rupiah";
import { useRepositories } from "~/providers/repositories";

import type { Wallet } from "../model/billing-repository";
import { CreditEntries } from "./credit-entries";

function refusal(error: unknown) {
  if (
    error instanceof ApiError &&
    error.status >= 400 &&
    error.status < 500 &&
    error.status !== 408
  )
    return error.title || m.prepaid_refused();
  return undefined;
}
function Services({ data }: { data: Wallet }) {
  return (
    <Card>
      <CardHeader title={m.prepaid_usage()} />
      <CardBody>
        <ul className="divide-y">
          {Object.entries(serviceNames).map(([id, label]) => {
            const row = data.usage.services.find((item) => item.feature === id);
            const tariff = data.tariffs.find((item) => item.feature === id)?.current;
            return (
              <li className="flex flex-wrap justify-between gap-2 py-3" key={id}>
                <div>
                  <strong>{label}</strong>
                  <p className="text-sm text-muted-foreground">
                    {m.prepaid_tariff()} ·{" "}
                    {tariff
                      ? formatRupiah(tariff.unitPrice) + " / " + unitNames[tariff.unitLabel]()
                      : m.prepaid_missing()}
                  </p>
                </div>
                <p className="tabular-nums">
                  {formatNumber(row?.quantity ?? 0)} · {formatRupiah(row?.amount ?? 0)}
                </p>
              </li>
            );
          })}
        </ul>
      </CardBody>
    </Card>
  );
}
type Props = { unit: string; canWrite: boolean };
function Requests({ unit, canWrite, requests }: Props & Pick<Wallet, "requests">) {
  const { billing } = useRepositories();
  const client = useQueryClient();
  const [amount, setAmount] = useState(0);
  const [reference, setReference] = useState("");
  const refresh = () => client.invalidateQueries({ queryKey: ["credits", unit] });
  return (
    <Card>
      <CardHeader title={m.prepaid_pending()} />
      <CardBody>
        <div className="grid gap-4">
          {!requests.length && <p>{m.prepaid_empty()}</p>}
          {requests.map((row) => (
            <div key={row.id} className="flex flex-wrap items-center justify-between gap-2">
              <strong>
                {row.reference} · {formatRupiah(row.amount)}
              </strong>
              {canWrite && (
                <ConfirmedForm
                  label={m.prepaid_cancel()}
                  refresh={refresh}
                  refusal={refusal}
                  prepare={() => ({
                    summary: row.reference + " · " + formatRupiah(row.amount),
                    submit: async (key) => {
                      await billing.cancel(unit, row.id, key);
                      setReference((current) => (current === row.reference ? "" : current));
                    },
                  })}
                />
              )}
            </div>
          ))}
          {canWrite && reference && (
            <output>
              {reference} · {m.prepaid_sent()}
            </output>
          )}
          {canWrite &&
            (requests.length >= 3 ? (
              <p>{m.prepaid_limit()}</p>
            ) : (
              <ConfirmedForm
                label={m.prepaid_request()}
                refusal={refusal}
                refresh={refresh}
                prepare={() => {
                  const parsed = CreateTopUpRequestBody.safeParse({ amount });
                  if (!parsed.success) return null;
                  const value = rupiahNumber(asRupiah(parsed.data.amount));
                  return {
                    summary: formatRupiah(value),
                    submit: async (key) => {
                      const result = await billing.request(unit, value, key);
                      setAmount(0);
                      setReference(result.reference);
                    },
                  };
                }}
              >
                <label>
                  {m.prepaid_amount()}
                  <RupiahInput value={amount} onValueChange={setAmount} />
                </label>
                <p className="text-sm text-muted-foreground">{m.prepaid_range()}</p>
              </ConfirmedForm>
            ))}
        </div>
      </CardBody>
    </Card>
  );
}
function Credits({ unit, canWrite }: Props) {
  const { billing } = useRepositories();
  const [month] = useState(() => formatIsoDate(new Date()).slice(0, 7));
  const query = useQuery({
    queryKey: ["credits", unit, month],
    queryFn: () => billing.wallet(unit, month),
    retry: false,
  });
  if (!query.isSuccess)
    return <ReadState failed={query.isError} retry={() => void query.refetch()} />;
  return (
    <>
      <WalletBalance balance={query.data.balance} />
      <div className="grid gap-4 @3xl:grid-cols-2">
        <Services data={query.data} />
        <Requests unit={unit} canWrite={canWrite} requests={query.data.requests} />
      </div>
      <CreditEntries unit={unit} />
    </>
  );
}
export function CreditsPage({ canWrite, unit }: { canWrite: boolean; unit: string | null }) {
  return (
    <Page>
      <PageHeader title={m.prepaid_credits()} />
      {unit ? (
        <Credits key={unit} unit={unit} canWrite={canWrite} />
      ) : (
        <PageMessage>{m.prepaid_unit()}</PageMessage>
      )}
    </Page>
  );
}
