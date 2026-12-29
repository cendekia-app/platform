import type {
  Contribution,
  ContributionMonth,
  UnitTransfer,
} from "@cendekia/api-client/accounting";
import { formatCalendarMonth, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { monthOf, monthsBetween, moveMonth } from "./months";

export type Mark = { text: string; tone: BadgeTone };

/** What the state of a transfer means for the unit that reads it. */
export function transferMark({ state, out }: Pick<UnitTransfer, "state" | "out">): Mark {
  switch (state) {
    case "sent":
      return out
        ? { text: m.acc_move_state_sent_out(), tone: "info" }
        : { text: m.acc_move_state_sent_in(), tone: "warning" };
    case "received":
      return { text: m.acc_move_state_received(), tone: "success" };
    case "refused":
      return { text: m.acc_move_state_refused(), tone: "danger" };
    case "cancelled":
    default:
      return { text: m.acc_move_state_cancelled(), tone: "neutral" };
  }
}

/** What the unit itself may undo now: the server keeps the same rule. */
export function undoable({ state, out }: Pick<UnitTransfer, "state" | "out">) {
  if (out) return state === "sent" || state === "refused" ? "cancel" : undefined;
  if (state === "received") return "receipt";
  return state === "refused" ? "refusal" : undefined;
}

export type Standing = "paid" | "on_way" | "part" | "unpaid" | "running" | "nothing";

/** How far a month of a contribution is paid. The month that still runs has no final share yet. */
export function standing(
  { month, due, sent, received }: ContributionMonth,
  share: number,
  today: string,
): Standing {
  const running = share > 0 && monthOf(month) === monthOf(today);
  if (due === undefined) {
    if (!sent) return running ? "running" : "unpaid";
    return received >= sent ? "paid" : "on_way";
  }
  if (running && (!due || sent < due)) return "running";
  if (!due) return "nothing";
  if (received >= due) return "paid";
  if (sent >= due) return "on_way";
  return sent ? "part" : "unpaid";
}

export function standingMark(one: ContributionMonth, share: number, today: string): Mark {
  switch (standing(one, share, today)) {
    case "paid":
      return { text: m.acc_due_paid(), tone: "success" };
    case "on_way":
      return { text: m.acc_due_on_way(), tone: "info" };
    case "part":
      return {
        text: m.acc_due_part({ amount: formatRupiah(left(one)) }),
        tone: "warning",
      };
    case "unpaid":
      return { text: m.acc_due_unpaid(), tone: "warning" };
    case "running":
      return { text: m.acc_due_running(), tone: "neutral" };
    case "nothing":
    default:
      return { text: m.acc_due_nothing(), tone: "neutral" };
  }
}

export const left = ({ due = 0, sent }: ContributionMonth) => Math.max(0, due - sent);

export type Owed = { contribution: Contribution; month: ContributionMonth };

/** The months a school still has to send, the oldest first. */
export const owed = (items: readonly Contribution[], today: string): Owed[] =>
  items
    .filter(({ out }) => out)
    .flatMap((contribution) =>
      contribution.months
        .filter((month) => ["unpaid", "part"].includes(standing(month, contribution.share, today)))
        .map((month) => ({ contribution, month })),
    )
    .toSorted((a, b) => a.month.month.localeCompare(b.month.month));

/** "Rp 500.000" or "2,5% dari biaya sekolah". */
export const askedText = ({ amount, share }: Pick<Contribution, "amount" | "share">) =>
  share
    ? m.acc_due_share_text({ percent: (share / 100).toLocaleString("id-ID") })
    : formatRupiah(amount);

export const paysText = ({ paysName, pays }: Pick<UnitTransfer, "paysName" | "pays">) =>
  pays && m.acc_due_memo({ name: paysName, month: formatCalendarMonth(monthOf(pays.month)) });

/** "2,5" typed by a person, in hundredths of a percent; undefined when it is not a share up to 100. */
export function shareOf(text: string): number | undefined {
  if (!/^\d{1,3}([.,]\d{1,2})?$/.test(text.trim())) return undefined;
  const share = Math.round(Number(text.trim().replace(",", ".")) * 100);
  return share >= 1 && share <= 10_000 ? share : undefined;
}

/** The months after which a contribution may stop, newest first; `never` takes back one that nobody paid. */
export function lastMonths({ firstMonth, months }: Contribution, today: string) {
  const first = monthOf(firstMonth);
  const paid = months.find(({ sent }) => sent > 0);
  const from = paid ? monthOf(paid.month) : first;
  const next = moveMonth(monthOf(today), 1);
  return {
    months: monthsBetween(from, next > from ? next : from).toReversed(),
    never: paid ? undefined : moveMonth(first, -1),
  };
}

/** Every month that any school is asked for, newest first. */
export const askedMonths = (items: readonly Contribution[]) =>
  [...new Set(items.flatMap(({ months }) => months.map(({ month }) => monthOf(month))))]
    .toSorted()
    .toReversed();
