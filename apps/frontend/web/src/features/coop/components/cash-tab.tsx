import type { CoopCash, CoopCorrection, CoopMovement } from "@cendekia/api-client/coop";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Block } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import {
  ArrowsLeftRightIcon,
  BankIcon,
  ChartLineUpIcon,
  HandCoinsIcon,
  PackageIcon,
  PiggyBankIcon,
} from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { type CorrectionRequest, CorrectionsCard } from "~/components/desk/corrections-card";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { momentText } from "~/lib/day-text";
import { sumRupiah } from "~/lib/rupiah";

import { coopApi, keys } from "../hooks/coop-api";
import { goodsText, movementNames } from "../model/words";
import type { TabProps } from "./coop-page";
import { CorrectMovement, MovementRow } from "./movement-row";
import { PaymentDialog } from "./payment-dialog";

const requestOf = ({ movement, memberName, ...request }: CoopCorrection): CorrectionRequest => ({
  ...request,
  title: m.cnt_correction_of({
    what: movementNames[movement.kind](),
    amount: formatRupiah(movement.amount),
  }),
  about: [memberName, goodsText(movement.lines), movement.note, momentText(movement.recordedAt)]
    .filter(Boolean)
    .join(". "),
});

type View = "records" | "corrections";
type Asked = "pay" | CoopMovement;

/** Where the money of the cooperative is, and what it was used for (0071 FR-006, FR-007, FR-020). */
export function CashTab({ unit, officer, onSaved }: TabProps) {
  const query = useQuery({ queryKey: keys.cash(unit), queryFn: () => coopApi.cash(unit) });
  const corrections = useQuery({
    queryKey: keys.corrections(unit),
    queryFn: () => coopApi.corrections(unit),
  });
  const [view, show] = useState<View>("records");
  const [asked, ask] = useState<Asked>();
  const close = () => ask(undefined);
  const settle = (text: string) => {
    onSaved(text);
    close();
  };
  const cash = query.data;
  const waiting = corrections.data?.items.filter(({ state }) => state === "asked").length;
  if (!cash)
    return (
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage}>
            {() => null}
          </ListState>
        </Card>
      </Block>
    );
  return (
    <>
      <Block>
        <FigureStrip
          items={[
            {
              label: m.cps_cash(),
              value: formatRupiah(sumRupiah(cash.pots.map(({ amount }) => amount))),
              icon: <HandCoinsIcon />,
            },
            { label: m.cps_bank(), value: formatRupiah(cash.bank), icon: <BankIcon /> },
            { label: m.cps_worth(), value: formatRupiah(cash.stock), icon: <PackageIcon /> },
            {
              label: m.cps_result(),
              value: formatRupiah(cash.result),
              icon: <ChartLineUpIcon />,
            },
          ]}
        />
      </Block>
      <Block className="grid items-start gap-3 @4xl:grid-cols-[2fr_3fr]">
        <Places cash={cash} onPay={officer ? () => ask("pay") : undefined} />
        <div className="flex min-w-0 flex-col gap-3">
          <Segmented<View>
            className="self-start"
            label={m.cps_tab_cash()}
            value={view}
            onChange={show}
            options={[
              { value: "records", label: m.cps_money_records() },
              { value: "corrections", label: m.cnt_corrections(), count: waiting || undefined },
            ]}
          />
          {view === "records" ? (
            <Card>
              <CardHeader icon={<ArrowsLeftRightIcon />} title={m.cps_money_records()} />
              <CardBody>
                {cash.movements.length === 0 ? (
                  <p className="text-sm text-muted-foreground">{m.cps_money_none()}</p>
                ) : (
                  <ul className="divide-y">
                    {cash.movements.map((movement) => (
                      <MovementRow
                        key={movement.id}
                        movement={movement}
                        onCorrect={officer ? ask : undefined}
                      />
                    ))}
                  </ul>
                )}
              </CardBody>
            </Card>
          ) : (
            <CorrectionsCard
              query={{
                data: corrections.data?.items.map(requestOf),
                isError: corrections.isError,
                error: corrections.error,
                refetch: corrections.refetch,
              }}
              decide={(id, approve) => coopApi.decide(unit, id, approve)}
              onSaved={onSaved}
            />
          )}
        </div>
      </Block>
      {asked === "pay" && (
        <PaymentDialog unit={unit} cash={cash} onSaved={settle} onClose={close} />
      )}
      {typeof asked === "object" && (
        <CorrectMovement unit={unit} movement={asked} onSaved={settle} onClose={close} />
      )}
    </>
  );
}

function Places({ cash: { pots, funds }, onPay }: { cash: CoopCash; onPay?: () => void }) {
  return (
    <div className="flex min-w-0 flex-col gap-3">
      <Card>
        <CardHeader
          icon={<HandCoinsIcon />}
          title={m.cps_held()}
          actions={
            onPay && (
              <Button variant="primary" className="pointer-coarse:min-h-11" onClick={onPay}>
                {m.cps_pay()}
              </Button>
            )
          }
        />
        <CardBody>
          <Facts
            items={pots.map(({ staffName, mine, amount }) => ({
              label: mine ? m.cnt_mine({ name: staffName }) : staffName,
              value: formatRupiah(amount),
            }))}
          />
        </CardBody>
      </Card>
      {funds.length > 0 && (
        <Card>
          <CardHeader icon={<PiggyBankIcon />} title={m.cps_funds()} />
          <CardBody>
            <Facts
              items={funds.map(({ name, amount }) => ({
                label: name,
                value: formatRupiah(amount),
              }))}
            />
          </CardBody>
        </Card>
      )}
    </div>
  );
}
