import type { PocketMoney, PocketMovement, PocketPupil } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import {
  BankIcon,
  HandCoinsIcon,
  SlidersHorizontalIcon,
  StorefrontIcon,
  WalletIcon,
} from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage, problemCode } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { sumRupiah } from "~/lib/rupiah";

import { canteenApi, keys } from "../hooks/canteen-api";
import { CorrectDialog } from "./correct-dialog";
import { CorrectionsCard } from "./corrections-card";
import { KeeperCash } from "./keeper-cash";
import { MoveCashDialog } from "./move-cash-dialog";
import { PupilSheet } from "./pupil-sheet";
import { PupilsCard } from "./pupils-card";
import { RecordDialog } from "./record-dialog";
import { RulesDialog } from "./rules-dialog";

export type PocketAccess = {
  record: boolean;
  limit: boolean;
  ask: boolean;
  decide: boolean;
  rules: boolean;
};

/** What pupils left with the school, for who keeps it and who leads (0070 FR-015). */
export function PocketPage({ unit, can }: { unit: string | null; can: PocketAccess }) {
  return unit ? <Pocket key={unit} unit={unit} can={can} /> : <PickUnit title={m.nav_pocket()} />;
}

type View = "pupils" | "cash" | "corrections";
type Asked =
  | { form: "rules" | "move" }
  | { form: "correct"; movement: PocketMovement }
  | { form: "record"; way: "in" | "out"; pupils: PocketPupil[]; done?: () => void };

function Pocket({ unit, can }: { unit: string; can: PocketAccess }) {
  const client = useQueryClient();
  const [view, show] = useState<View>("pupils");
  const [opened, open] = useState<PocketPupil>();
  const [asked, ask] = useState<Asked>();
  const query = useQuery({ queryKey: keys.money(unit), queryFn: () => canteenApi.money(unit) });
  const corrections = useQuery({
    queryKey: keys.corrections(unit),
    queryFn: () => canteenApi.corrections(unit),
    enabled: query.isSuccess,
  });
  const rules = useQuery({
    queryKey: keys.rules(unit),
    queryFn: () => canteenApi.rules(unit),
    enabled: can.rules,
  });
  const close = () => ask(undefined);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.all(unit) });
    toast.success(text);
    close();
  };
  const money = query.data;
  const pending =
    corrections.data?.items.filter(({ state }) => state === "asked").length || undefined;
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_pocket()}
        actions={
          rules.data && (
            <Button className="pointer-coarse:min-h-11" onClick={() => ask({ form: "rules" })}>
              <SlidersHorizontalIcon aria-hidden />
              {m.cnt_rules()}
            </Button>
          )
        }
      />
      {money ? (
        <>
          <Block>
            <Figures money={money} />
          </Block>
          <Segmented<View>
            className="self-start"
            label={m.nav_pocket()}
            value={view}
            onChange={show}
            options={[
              { value: "pupils", label: m.cnt_pupils() },
              { value: "cash", label: m.cnt_held() },
              { value: "corrections", label: m.cnt_corrections(), count: pending },
            ]}
          />
          <Block>
            {view === "pupils" && (
              <PupilsCard
                pupils={money.pupils}
                canRecord={can.record}
                onOpen={open}
                onRecord={(way, pupils, done) => ask({ form: "record", way, pupils, done })}
              />
            )}
            {view === "cash" && (
              <KeeperCash
                money={money}
                onMove={can.record ? () => ask({ form: "move" }) : undefined}
                onCorrect={can.ask ? (movement) => ask({ form: "correct", movement }) : undefined}
              />
            )}
            {view === "corrections" && (
              <CorrectionsCard
                unit={unit}
                query={corrections}
                canDecide={can.decide}
                onSaved={settle}
              />
            )}
          </Block>
        </>
      ) : (
        <Block>
          <Card>
            {problemCode(query.error) === "keeper-only" ? (
              <EmptyState
                icon={<WalletIcon />}
                title={m.cnt_no_task()}
                description={m.cnt_no_task_hint()}
              />
            ) : (
              <ListState query={query} explain={errorMessage}>
                {() => null}
              </ListState>
            )}
          </Card>
        </Block>
      )}
      {opened && (
        <PupilSheet
          unit={unit}
          pupil={opened}
          can={can}
          onRecord={(way) => ask({ form: "record", way, pupils: [opened] })}
          onSaved={settle}
          onClose={() => open(undefined)}
        />
      )}
      {asked && money && (
        <AskedForm
          {...{ unit, asked, money }}
          rules={rules.data}
          onSaved={settle}
          onClose={close}
        />
      )}
    </Page>
  );
}

function AskedForm({
  asked,
  money,
  rules,
  onSaved,
  ...shared
}: {
  unit: string;
  asked: Asked;
  money: PocketMoney;
  rules?: Parameters<typeof RulesDialog>[0]["rules"];
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  switch (asked.form) {
    case "rules":
      return rules && <RulesDialog {...shared} rules={rules} onSaved={onSaved} />;
    case "move":
      return (
        <MoveCashDialog
          {...shared}
          pots={money.pots}
          canUseBank={money.canUseBank}
          onSaved={onSaved}
        />
      );
    case "correct":
      return <CorrectDialog {...shared} movement={asked.movement} onSaved={onSaved} />;
    case "record":
      return (
        <RecordDialog
          {...shared}
          way={asked.way}
          pupils={asked.pupils}
          canUseBank={money.canUseBank}
          onSaved={(text) => {
            asked.done?.();
            onSaved(text);
          }}
        />
      );
  }
}

/** A keeper sees their own cash; who may see all of it sees where the money is and what is owed. */
function Figures({ money: { pupils, pots, bank, owed } }: { money: PocketMoney }) {
  const balances = {
    label: m.cnt_balances(),
    value: formatRupiah(sumRupiah(pupils.map(({ balance }) => balance))),
    icon: <WalletIcon />,
  };
  const cash = (some: typeof pots) =>
    formatRupiah(sumRupiah(some.map(({ amount }) => amount ?? 0)));
  return (
    <FigureStrip
      items={
        bank === undefined || owed === undefined
          ? [
              {
                label: m.cnt_my_cash(),
                value: cash(pots.filter(({ mine }) => mine)),
                icon: <HandCoinsIcon />,
              },
              balances,
            ]
          : [
              balances,
              { label: m.cnt_all_cash(), value: cash(pots), icon: <HandCoinsIcon /> },
              { label: m.cnt_bank(), value: formatRupiah(bank), icon: <BankIcon /> },
              { label: m.cnt_owed(), value: formatRupiah(owed), icon: <StorefrontIcon /> },
            ]
      }
    />
  );
}
