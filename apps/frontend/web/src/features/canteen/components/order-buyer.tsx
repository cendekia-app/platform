import type { StallBuyer } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { type Ref, useEffect, useRef } from "react";

import { errorMessage } from "~/api/errors";
import { PupilSearch } from "~/components/desk/pupil-finder";
import { ListState } from "~/components/directory/directory-card";
import { unbroken } from "~/lib/rupiah";

import { canteenApi } from "../hooks/canteen-api";
import type { useTill } from "../hooks/use-till";
import { leftFor } from "../model/waiting-sale";

/** Finds the pupil of an order by name or card, then shows who it is. */
export function OrderBuyer({
  unit,
  stall,
  till: { buyers, waiting, offline },
  buyer,
  finder,
  onPick,
}: {
  unit: string;
  stall: string;
  till: Pick<ReturnType<typeof useTill>, "buyers" | "waiting" | "offline">;
  buyer?: StallBuyer;
  finder: Ref<Pick<HTMLInputElement, "focus">>;
  onPick: (buyer: StallBuyer | undefined) => void;
}) {
  if (buyer)
    return (
      <Chosen
        key={buyer.studentId}
        buyer={buyer}
        left={leftFor(buyer, waiting)}
        onChange={() => onPick(undefined)}
      />
    );
  return (
    // What was read before the connection went is still good to sell with.
    <ListState query={buyers.data ? { ...buyers, isError: false } : buyers} explain={errorMessage}>
      {({ items }) => (
        <PupilSearch
          compact
          ref={finder}
          pupils={items.map((one) => ({
            key: one.studentId,
            name: one.name,
            className: one.className,
            aside: (
              <span className="text-sm text-muted-foreground tabular">
                {formatRupiah(leftFor(one, waiting))}
              </span>
            ),
          }))}
          onPick={(id) => onPick(items.find(({ studentId }) => studentId === id))}
          onCard={async (code) => {
            if (offline) return m.cnt_card_offline();
            try {
              onPick(await canteenApi.buyerOf(unit, stall, code));
              return undefined;
            } catch (error) {
              return errorMessage(error);
            }
          }}
        />
      )}
    </ListState>
  );
}

/** Who the order is for, with what they can still spend and never the balance (0070 FR-010). */
function Chosen({
  buyer: { name, className },
  left,
  onChange,
}: {
  buyer: StallBuyer;
  left: number;
  onChange: () => void;
}) {
  const change = useRef<HTMLButtonElement>(null);
  // The field that had the cursor is gone, so the keyboard goes on from here.
  useEffect(() => change.current?.focus({ preventScroll: true }), []);
  return (
    <div className="flex items-start justify-between gap-3">
      <div className="min-w-0">
        <p className="text-lg font-semibold wrap-anywhere">{name}</p>
        <p className="text-sm text-muted-foreground">{className}</p>
        <p className="mt-1 text-sm">{m.cnt_left_today({ amount: unbroken(left) })}</p>
      </div>
      <Button ref={change} className="shrink-0 pointer-coarse:min-h-11" onClick={onChange}>
        {m.cnt_other_pupil()}
      </Button>
    </div>
  );
}
