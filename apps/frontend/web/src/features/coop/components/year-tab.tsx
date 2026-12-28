import type { CoopProfit, CoopYear } from "@cendekia/api-client/coop";
import { formatDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { ChartLineUpIcon, HandCoinsIcon, PrinterIcon, ScalesIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";

import { coopApi, keys } from "../hooks/coop-api";
import { percentText } from "../model/division";
import { balanceOf, resultOf } from "../model/year";
import { ApproveDialog } from "./approve-dialog";
import type { TabProps } from "./coop-page";
import { DivisionDialog } from "./division-dialog";
import { DivisionSheet } from "./division-paper";

/** The first year the cooperative can have used this. */
const first = 2026;

type Asked = "divide" | "approve" | "print";

/** A year for the members' meeting: the result, what the cooperative has and owes, and who gets what (0071 FR-017 to FR-019). */
export function YearTab({ unit, officer, onSaved }: TabProps) {
  const [now] = useState(() => new Date().getFullYear());
  const [year, go] = useState(now);
  const query = useQuery({
    queryKey: keys.year(unit, year),
    queryFn: () => coopApi.year(unit, year),
  });
  const [asked, ask] = useState<Asked>();
  const close = () => ask(undefined);
  const settle = (text: string) => {
    onSaved(text);
    close();
  };
  const years = Array.from({ length: Math.max(now - first, 0) + 2 }, (_, i) => now - i);
  const data = query.data;
  return (
    <>
      <Block>
        <Select
          aria-label={m.cps_year()}
          className="w-40"
          value={String(year)}
          onValueChange={(next) => go(Number(next))}
          options={years.map((one) => ({ value: String(one), label: String(one) }))}
        />
      </Block>
      {data ? (
        <>
          <Block className="grid items-start gap-3 @4xl:grid-cols-2">
            <Card>
              <CardHeader
                icon={<ChartLineUpIcon />}
                title={m.cps_result_of({ year: String(year) })}
              />
              <CardBody>
                <Facts items={resultOf(data)} />
              </CardBody>
            </Card>
            <Card>
              <CardHeader
                icon={<ScalesIcon />}
                title={m.cps_balance()}
                description={year === now ? m.cps_balance_now() : m.cps_balance_end()}
              />
              <CardBody>
                <Facts items={balanceOf(data)} />
              </CardBody>
            </Card>
          </Block>
          <Block>
            <Division year={data} officer={officer} past={year < now} onAsk={ask} />
          </Block>
        </>
      ) : (
        <Block>
          <Card>
            <ListState query={query} explain={errorMessage}>
              {() => null}
            </ListState>
          </Card>
        </Block>
      )}
      {data && asked === "divide" && (
        <DivisionDialog unit={unit} year={year} result={data} onSaved={settle} onClose={close} />
      )}
      {data?.profit && asked === "approve" && (
        <ApproveDialog
          unit={unit}
          year={year}
          version={data.profit.version}
          amount={data.profit.amount}
          members={data.profit.shares.length}
          onSaved={settle}
          onClose={close}
        />
      )}
      {data?.profit && asked === "print" && (
        <DivisionSheet unit={unit} year={year} profit={data.profit} onClose={close} />
      )}
    </>
  );
}

function Division({
  year: { divisible, profit },
  officer,
  past,
  onAsk,
}: {
  year: CoopYear;
  officer: boolean;
  /** Only a year that is over can be divided. */
  past: boolean;
  onAsk: (form: Asked) => void;
}) {
  const divide = officer && divisible && (
    <Button
      variant={profit ? "secondary" : "primary"}
      className="pointer-coarse:min-h-11"
      onClick={() => onAsk("divide")}
    >
      {profit ? m.cps_divide_again() : m.cps_divide()}
    </Button>
  );
  if (!profit)
    return (
      <Card>
        <CardHeader icon={<HandCoinsIcon />} title={m.cps_division()} />
        <EmptyState
          title={divisible ? m.cps_division_none() : m.cps_division_closed()}
          description={
            divisible
              ? m.cps_division_none_hint()
              : past
                ? m.cps_division_no_profit()
                : m.cps_division_year_open()
          }
          action={divide || undefined}
        />
      </Card>
    );
  return (
    <Card>
      <CardHeader
        icon={<HandCoinsIcon />}
        title={m.cps_division()}
        description={standingOf(profit)}
        actions={
          <>
            <Button className="pointer-coarse:min-h-11" onClick={() => onAsk("print")}>
              <PrinterIcon aria-hidden />
              {m.cps_print()}
            </Button>
            {divide}
            {profit.approvable && (
              <Button
                variant="primary"
                className="pointer-coarse:min-h-11"
                onClick={() => onAsk("approve")}
              >
                {m.cps_approve()}
              </Button>
            )}
          </>
        }
      />
      <CardBody className="flex flex-col gap-3">
        <Badge className="self-start" tone={profit.meetingOn ? "success" : "warning"}>
          {profit.meetingOn ? m.cps_approved() : m.cps_waiting()}
        </Badge>
        <Facts
          items={profit.parts.map(({ name, permille, amount }) => ({
            label: m.cps_part_of({ name, percent: percentText(permille) }),
            value: formatRupiah(amount),
          }))}
        />
      </CardBody>
      <div className="border-t">
        <DataList
          columns={columns}
          empty={m.cps_shares_none()}
          rows={profit.shares.map((share) => ({
            key: share.memberId,
            cells: [
              <span key="name" className="flex min-w-0 flex-col gap-0.5">
                <span className="wrap-anywhere">{share.name}</span>
                <span className="font-normal text-muted-foreground">
                  {m.cps_number_of({
                    number: formatNumber(share.number),
                    who: share.className || m.cps_staff(),
                  })}
                </span>
              </span>,
              formatRupiah(share.fromSavings),
              formatRupiah(share.fromPurchases),
              formatRupiah(share.fromSavings + share.fromPurchases),
            ],
          }))}
        />
      </div>
    </Card>
  );
}

const columns: DataColumn[] = [
  { label: m.cps_member(), main: true },
  { label: m.cps_from_savings(), width: "w-36", align: "right", hide: "@2xl" },
  { label: m.cps_from_purchases(), width: "w-36", align: "right", hide: "@2xl" },
  { label: m.cps_gets(), width: "w-32", align: "right", strong: true },
];

const standingOf = ({ meetingOn, approvedBy, preparedBy }: CoopProfit) =>
  meetingOn
    ? m.cps_approved_by({ name: approvedBy, day: formatDate(new Date(meetingOn)) })
    : m.cps_prepared_by({ name: preparedBy });
