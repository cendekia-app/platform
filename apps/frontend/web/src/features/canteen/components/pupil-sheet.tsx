import type { PocketMovement, PocketPupil, PupilPocketMoney } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { type Fact, Facts } from "~/components/display/fact-list";
import { changeText, limitText } from "~/lib/pocket-money";

import { canteenApi, keys } from "../hooks/canteen-api";
import { CorrectDialog } from "./correct-dialog";
import { LimitDialog } from "./limit-dialog";
import { CorrectButton, MovementRow } from "./movement-row";
import type { PocketAccess } from "./pocket-page";

const shownAtOnce = 20;

/** The pocket money of one pupil: the balance, the limits and every record of the last 90 days. */
export function PupilSheet({
  unit,
  pupil,
  can,
  onRecord,
  onSaved,
  onClose,
}: {
  unit: string;
  pupil: PocketPupil;
  can: PocketAccess;
  onRecord: (way: "in" | "out") => void;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const query = useQuery({
    queryKey: keys.pupil(unit, pupil.studentId),
    queryFn: () => canteenApi.pupil(unit, pupil.studentId),
  });
  const [asked, ask] = useState<"limit" | PocketMovement>();
  const close = () => ask(undefined);
  const settle = (text: string) => {
    onSaved(text);
    close();
  };
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{pupil.name}</SheetTitle>
          <SheetDescription>
            {pupil.leftSchool ? m.cnt_left_about() : pupil.className}
          </SheetDescription>
        </SheetHeader>
        <SheetBody>
          <ListState query={query} explain={errorMessage}>
            {(money) => (
              <div className="flex flex-col gap-6">
                <Balance money={money} onLimit={can.limit ? () => ask("limit") : undefined} />
                <Records money={money} onCorrect={can.ask ? ask : undefined} />
              </div>
            )}
          </ListState>
        </SheetBody>
        {can.record && (
          <SheetFooter className="grid grid-cols-2 gap-2">
            <Button className="min-h-11" onClick={() => onRecord("out")}>
              {m.cnt_out()}
            </Button>
            <Button variant="primary" className="min-h-11" onClick={() => onRecord("in")}>
              {m.cnt_in()}
            </Button>
          </SheetFooter>
        )}
        {asked === "limit" && query.data && (
          <LimitDialog unit={unit} pupil={query.data} onSaved={settle} onClose={close} />
        )}
        {typeof asked === "object" && (
          <CorrectDialog unit={unit} movement={asked} onSaved={settle} onClose={close} />
        )}
      </SheetContent>
    </Sheet>
  );
}

function Balance({ money, onLimit }: { money: PupilPocketMoney; onLimit?: () => void }) {
  const { balance, spentToday, spendable, schoolLimit, ownLimit, ownLimitBy } = money;
  const facts: Fact[] = [
    { label: m.pkt_balance(), value: formatRupiah(balance), strong: true },
    { label: m.pkt_spent_today(), value: formatRupiah(spentToday) },
    { label: m.cnt_spendable(), value: formatRupiah(spendable) },
    { label: m.pkt_limit_school(), value: limitText(schoolLimit) },
    {
      label: ownLimitBy === "guardian" ? m.cnt_limit_by_guardian() : m.cnt_limit_by_school(),
      value: limitText(ownLimit),
    },
  ];
  return (
    <section aria-label={m.pkt_balance()}>
      <Facts items={facts} />
      {onLimit && (
        <Button className="mt-3 pointer-coarse:min-h-11" onClick={onLimit}>
          {m.cnt_limit_change()}
        </Button>
      )}
    </section>
  );
}

function Records({
  money: { movements },
  onCorrect,
}: {
  money: PupilPocketMoney;
  onCorrect?: (movement: PocketMovement) => void;
}) {
  const [all, showAll] = useState(false);
  return (
    <section aria-label={m.cnt_records()}>
      <h3 className="font-medium">{m.cnt_records()}</h3>
      {movements.length === 0 ? (
        <p className="mt-1 text-sm text-muted-foreground">{m.pkt_none()}</p>
      ) : (
        <ul className="mt-1 divide-y">
          {(all ? movements : movements.slice(0, shownAtOnce)).map((movement) => (
            <MovementRow
              key={movement.id}
              movement={movement}
              amount={changeText(movement)}
              action={<CorrectButton {...{ movement, onCorrect }} />}
            />
          ))}
        </ul>
      )}
      {!all && movements.length > shownAtOnce && (
        <Button className="mt-3 pointer-coarse:min-h-11" onClick={() => showAll(true)}>
          {m.deposit_more()}
        </Button>
      )}
    </section>
  );
}
