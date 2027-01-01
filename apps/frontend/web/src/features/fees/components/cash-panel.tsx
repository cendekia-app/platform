import type { FeeCashPocket } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { useMyStaffId } from "~/hooks/use-my-staff-id";
import { ignoreHeldEnter } from "~/lib/held-enter";

import { cash, handovers, submitCash } from "../hooks/fees-api";
import type { Access } from "../model/access";
import { streams } from "../model/words";
import { useRefresh } from "./fee-list";
import { HandoversPanel } from "./handovers-panel";

const places: Record<FeeCashPocket["kind"], () => string> = {
  staff: m.fee_cash_staff,
  safe: m.fee_cash_safe,
  bank: m.fee_cash_bank,
};

/** Fee money from the hands that took it to the safe: what I hold, what waits to be counted, and where the rest is. */
export function CashPanel({ unit, can }: { unit: string; can: Access }) {
  const { staffId } = useMyStaffId(unit);
  const query = useQuery({
    queryKey: ["fees", unit, "cash"],
    queryFn: () => cash(unit),
    gcTime: 0,
  });
  return (
    <>
      <ListState query={query} explain={errorMessage}>
        {(pockets) => {
          const mine = pockets.filter(
            (pocket) => pocket.kind === "staff" && pocket.holderStaffId === staffId,
          );
          const others = pockets.filter((pocket) => !mine.includes(pocket));
          return (
            <div className="grid items-start gap-3 @5xl:grid-cols-2">
              {can.submit && <Mine unit={unit} pockets={mine} staffId={staffId} />}
              {others.length > 0 && <Elsewhere pockets={others} />}
            </div>
          );
        }}
      </ListState>
      <h2 className="mt-3 text-base font-semibold">{m.fee_handovers()}</h2>
      <HandoversPanel unit={unit} can={can} staffId={staffId} />
    </>
  );
}

function Mine({
  unit,
  pockets,
  staffId,
}: {
  unit: string;
  pockets: FeeCashPocket[];
  staffId: string | null;
}) {
  const refresh = useRefresh(unit);
  const [asking, setAsking] = useState<FeeCashPocket>();
  const waiting = useQuery({
    queryKey: ["fees", unit, "handovers", "mine"],
    queryFn: async () => {
      const [open, disputed] = await Promise.all([
        handovers(unit, "open"),
        handovers(unit, "disputed"),
      ]);
      return [...open.items, ...disputed.items];
    },
    gcTime: 0,
  });
  const command = useCommand<FeeCashPocket["stream"], unknown>({
    send: (key, stream) => submitCash(unit, key, { stream }),
    done: () => {
      toast.success(m.fee_cash_submitted());
      setAsking(undefined);
      refresh();
    },
  });
  const held = pockets.filter(({ balance }) => balance);
  return (
    <Card pad className="gap-3 only:@5xl:col-span-2">
      <h2 className="text-base font-semibold">{m.fee_cash_mine()}</h2>
      {held.length === 0 ? (
        <p className="text-sm text-muted-foreground">{m.fee_cash_mine_none()}</p>
      ) : (
        <ul className="divide-y">
          {held.map((pocket) => (
            <li key={pocket.id} className="flex flex-wrap items-center gap-3 py-3 last:pb-0">
              <span className="flex min-w-0 flex-1 basis-40 flex-col">
                <span className="text-sm text-muted-foreground">{streams[pocket.stream]()}</span>
                <strong className="text-xl font-semibold tabular">
                  {formatRupiah(pocket.balance ?? 0)}
                </strong>
              </span>
              {waiting.data?.some(
                (row) => row.holderStaffId === staffId && row.stream === pocket.stream,
              ) ? (
                <Badge tone="info">{m.fee_cash_waiting()}</Badge>
              ) : (
                <Button
                  variant="primary"
                  disabled={!waiting.data}
                  onKeyDown={ignoreHeldEnter}
                  onClick={() => {
                    command.changed();
                    setAsking(pocket);
                  }}
                >
                  {m.fee_cash_submit()}
                </Button>
              )}
            </li>
          ))}
        </ul>
      )}
      <AlertDialog
        open={asking !== undefined}
        onOpenChange={(open) => !open && !command.busy && setAsking(undefined)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {m.fee_cash_submit_ask({ amount: formatRupiah(asking?.balance ?? 0) })}
            </AlertDialogTitle>
            <AlertDialogDescription>{m.fee_cash_submit_note()}</AlertDialogDescription>
            <Failure text={command.failure} />
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel asChild>
              <Button disabled={command.busy}>{m.period_cancel()}</Button>
            </AlertDialogCancel>
            <Button
              variant="primary"
              loading={command.busy}
              onKeyDown={ignoreHeldEnter}
              onClick={() => asking && command.run(asking.stream)}
            >
              {m.fee_cash_submit()}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Card>
  );
}

function Elsewhere({ pockets }: { pockets: FeeCashPocket[] }) {
  return (
    <Card pad className="gap-1 only:@5xl:col-span-2">
      <h2 className="text-base font-semibold">{m.fee_cash_where()}</h2>
      {(["fees", "contributions"] as const).map((stream) => {
        const rows = pockets.filter((pocket) => pocket.stream === stream);
        return (
          rows.length > 0 && (
            <section key={stream} className="flex flex-col pt-2">
              <h3 className="text-xs font-medium text-muted-foreground">{streams[stream]()}</h3>
              <Facts
                items={rows.map(({ kind, label, balance }) => ({
                  label: kind === "safe" ? label : `${label} (${places[kind]().toLowerCase()})`,
                  value: balance === undefined ? m.fee_cash_hidden() : formatRupiah(balance),
                }))}
              />
            </section>
          )
        );
      })}
    </Card>
  );
}
