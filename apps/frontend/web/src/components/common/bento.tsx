import { cn } from "@cendekia/ui/lib/utils";
import type { ReactNode } from "react";

import { Block } from "~/components/page/page";

/**
 * A dashboard's cards packed into full rows of a 12-column grid. Each card asks to be wide (8) or
 * narrow (4); cards are placed first-fit, so a card that drops out never leaves a hole, and a row
 * that comes up short widens what it holds (one card 12, two narrow cards 6 and 6).
 */
export type BentoItem = {
  key: string;
  size: "wide" | "narrow";
  render: (className: string) => ReactNode;
};

const WANT = { wide: 8, narrow: 4 } as const;
const SPAN: Record<number, string> = {
  4: "@5xl:col-span-4",
  6: "@5xl:col-span-6",
  8: "@5xl:col-span-8",
  12: "@5xl:col-span-12",
};

export function packBento(items: BentoItem[]): { item: BentoItem; span: number }[][] {
  const taken = Array.from({ length: items.length }, () => false);
  const rows: { item: BentoItem; span: number }[][] = [];

  for (let head = 0; head < items.length; head++) {
    if (taken[head]) continue;
    taken[head] = true;
    const first = items[head]!;
    const row: BentoItem[] = [first];
    let used: number = WANT[first.size];

    for (let i = head + 1; i < items.length && used < 12; i++) {
      if (taken[i]) continue;
      const candidate = items[i]!;
      const w = WANT[candidate.size];
      if (used + w <= 12) {
        taken[i] = true;
        used += w;
        row.push(candidate);
      }
    }

    const spans =
      used === 12
        ? row.map((it) => WANT[it.size])
        : row.length === 1
          ? [12]
          : row.map(() => 12 / row.length);
    rows.push(row.map((item, idx) => ({ item, span: spans[idx]! })));
  }

  return rows;
}

export function Bento({ items }: { items: BentoItem[] }) {
  return packBento(items).map((row) => {
    const narrow = row.filter((c) => c.item.size === "narrow");
    const lone = narrow.length % 2 === 1 ? narrow[narrow.length - 1] : undefined;
    return (
      <Block
        key={row.map((c) => c.item.key).join("+")}
        className="grid gap-3 @3xl:grid-cols-2 @5xl:grid-cols-12"
      >
        {row.map((c) =>
          c.item.render(
            cn(SPAN[c.span], (c.item.size === "wide" || c === lone) && "@3xl:col-span-2"),
          ),
        )}
      </Block>
    );
  });
}

const STAT_COLS: Record<number, string> = {
  1: "grid-cols-1",
  2: "grid-cols-1 @xl:grid-cols-2",
  3: "grid-cols-1 @xl:grid-cols-3",
  4: "grid-cols-2 @5xl:grid-cols-4",
};

/** Columns for a row of stat cards, so three cards fill the row instead of leaving a fourth slot empty. */
export const statGrid = (count: number) =>
  cn("grid gap-3", STAT_COLS[Math.max(1, Math.min(count, 4))]);
