import type { CanteenStall, StallBuyer, StallBuyers } from "@cendekia/api-client/canteen";
import { onlineManager, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  useCallback,
  useEffect,
  useEffectEvent,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";

import type { Cart } from "../model/cart";
import { newSale, type WaitingSale } from "../model/waiting-sale";
import { canteenApi, keys } from "./canteen-api";
import { deskOf, dropSale, keepSale, readSales } from "./sale-store";
import { sendSale } from "./send-sale";

const tryAgainAfter = 15_000;
const subscribeOnline = (listener: () => void) => onlineManager.subscribe(listener);
const readOnline = () => onlineManager.isOnline();

/** What the till says after a purchase; `kept` when it waits on the device. */
export type Sold = { buyer: StallBuyer; amount: number; kept: boolean };

/**
 * Sells at one stall, also while the connection is gone (0070 FR-013). A purchase without an answer is kept on the device
 * and sent again under its key until the school records or refuses it.
 */
export function useTill(unit: string, stall: CanteenStall, account: string) {
  const client = useQueryClient();
  const desk = deskOf(account, unit, stall.id);
  const online = useSyncExternalStore(subscribeOnline, readOnline);
  /** The last request got no answer, whatever the browser says about the connection. */
  const [cut, setCut] = useState(false);
  const [waiting, setWaiting] = useState<readonly WaitingSale[]>([]);
  const [busy, setBusy] = useState(false);
  const [refusal, refuse] = useState<string>();
  const sending = useRef(false);

  const buyers = useQuery({
    queryKey: keys.buyers(unit, stall.id),
    queryFn: () => canteenApi.buyers(unit, stall.id),
    // The school checks every purchase, and each read of this list is written to its log.
    staleTime: 5 * 60_000,
  });

  const learn = useCallback(
    (buyer: StallBuyer) =>
      client.setQueryData<StallBuyers>(
        keys.buyers(unit, stall.id),
        (list) =>
          list && {
            items: list.items.map((one) => (one.studentId === buyer.studentId ? buyer : one)),
          },
      ),
    [client, unit, stall.id],
  );
  const forget = (sale: WaitingSale) => {
    dropSale(desk, sale);
    setWaiting((before) => before.filter(({ key }) => key !== sale.key));
  };
  const replace = (sale: WaitingSale) => {
    void keepSale(desk, sale);
    setWaiting((before) => before.map((one) => (one.key === sale.key ? sale : one)));
  };

  /** One after the other, oldest first; without an answer the rest waits too. */
  async function sendWaiting() {
    if (sending.current || !onlineManager.isOnline()) return;
    sending.current = true;
    try {
      for (const sale of waiting) {
        if (sale.refused) continue;
        // oxlint-disable-next-line no-await-in-loop -- the school takes them in the order they were made
        const outcome = await sendSale(unit, stall.id, sale, true);
        setCut(outcome.is === "unknown");
        if (outcome.is === "unknown") return;
        if (outcome.is === "refused") replace({ ...sale, refused: outcome.why });
        else {
          forget(sale);
          learn(outcome.sale.buyer);
        }
      }
      void client.invalidateQueries({ queryKey: keys.sales(unit, stall.id) });
    } finally {
      sending.current = false;
    }
  }

  const send = useEffectEvent(sendWaiting);
  useEffect(() => {
    let left = false;
    const restore = async () => {
      const kept = await readSales(desk);
      if (!left)
        setWaiting((now) => [
          ...kept,
          ...now.filter(({ key }) => !kept.some((one) => one.key === key)),
        ]);
    };
    void restore();
    return () => {
      left = true;
    };
  }, [desk]);
  const queued = waiting.filter(({ refused }) => !refused).length;
  useEffect(() => {
    if (!queued || !online) return undefined;
    const attempt = () => void send();
    const first = window.setTimeout(attempt);
    const again = window.setInterval(attempt, tryAgainAfter);
    return () => {
      window.clearTimeout(first);
      window.clearInterval(again);
    };
  }, [queued, online]);

  /** Answers undefined when the school refused it; `refusal` then says why and the cart stays. */
  async function sell(buyer: StallBuyer, cart: Cart): Promise<Sold | undefined> {
    const sale = newSale(stall.menu, cart, buyer, new Date());
    const amount = sale.total;
    refuse(undefined);
    if (online && !cut) {
      setBusy(true);
      const outcome = await sendSale(unit, stall.id, sale, false);
      setBusy(false);
      if (outcome.is === "recorded") {
        learn(outcome.sale.buyer);
        void client.invalidateQueries({ queryKey: keys.sales(unit, stall.id) });
        return { buyer: outcome.sale.buyer, amount, kept: false };
      }
      if (outcome.is === "refused") {
        refuse(outcome.why);
        if (outcome.code === "menu-changed")
          void client.invalidateQueries({ queryKey: keys.stalls(unit) });
        return undefined;
      }
      setCut(true);
    }
    setWaiting((before) => [...before, sale]);
    await keepSale(desk, sale);
    return { buyer, amount, kept: true };
  }

  return {
    buyers,
    waiting,
    queued,
    offline: !online || cut,
    busy,
    refusal,
    clearRefusal: () => refuse(undefined),
    sell,
    /** Sends a refused purchase once more, such as after the guardian brought money. */
    retry: ({ refused: _, ...sale }: WaitingSale) => replace(sale),
    forget,
  };
}
