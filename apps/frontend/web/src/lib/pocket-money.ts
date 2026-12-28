import type { PocketMovement, PocketPurchaseLine } from "@cendekia/api-client/canteen";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

type Kind = PocketMovement["kind"];

export const pocketKinds: Record<Kind, () => string> = {
  deposit: m.pkt_deposit,
  allowance: m.pkt_allowance,
  need: m.pkt_need,
  returned: m.pkt_returned,
  sale: m.pkt_sale,
  refund: m.pkt_refund,
  stall_payment: m.cnt_paid_stall,
  handover: m.cnt_handover,
  from_bank: m.cnt_from_bank,
  to_bank: m.cnt_to_bank,
};

/** What the movement did to the balance of the pupil, with its sign. */
export const changeText = ({ kind, amount }: { kind: Kind; amount: number }) =>
  (kind === "deposit" || kind === "refund" ? "+" : "−") + formatRupiah(amount);

/** "Roti isi × 2, Buku tulis". */
export const boughtText = (lines: readonly PocketPurchaseLine[]) =>
  lines
    .map(({ name, quantity }) => {
      const what = name || m.pkt_off_menu();
      return quantity > 1 ? `${what} × ${formatNumber(quantity)}` : what;
    })
    .join(", ");

export const limitText = (limit: number | undefined) =>
  limit === undefined ? m.pkt_limit_none() : limit === 0 ? m.pkt_limit_stop() : formatRupiah(limit);
