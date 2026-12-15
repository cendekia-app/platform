import { cn } from "@cendekia/ui/lib/utils";
import type { ReactNode } from "react";

import { Block } from "./page";

/**
 * A card on a bento page. It asks to be wide (8 of 12 columns) or narrow (4) and renders itself with the span class it
 * is given, so the card stays the grid item and keeps its own focus and landmarks.
 */
export type BentoItem = {
  key: string;
  size: "wide" | "narrow";
  render: (className: string) => ReactNode;
};

type Placed = { item: BentoItem; span: number };

const WANT = { wide: 8, narrow: 4 } as const;
const SPAN: Record<number, string> = {
  4: "@5xl:col-span-4",
  6: "@5xl:col-span-6",
  8: "@5xl:col-span-8",
  12: "@5xl:col-span-12",
};

/**
 * Packs cards into full rows of 12 in the order given (spec 0031, AC-022), so the screen, the DOM and the Tab order
 * always agree. A card that does not fit starts the next row; a row that comes up short widens what it holds (one card
 * takes 12, two narrow cards take 6 each), so a card that drops out never leaves a hole.
 */
export function packBento(items: readonly BentoItem[]): Placed[][] {
  const rows: BentoItem[][] = [];
  let used = 12;
  for (const item of items) {
    const want = WANT[item.size];
    if (used + want > 12) {
      rows.push([]);
      used = 0;
    }
    rows.at(-1)?.push(item);
    used += want;
  }
  return rows.map((row) => {
    const full = row.reduce((sum, it) => sum + WANT[it.size], 0) === 12;
    return row.map((item) => ({ item, span: full ? WANT[item.size] : 12 / row.length }));
  });
}

/**
 * A page's cards as a bento grid. On a tablet the grid has two columns: a wide card, or a narrow card left alone at the
 * end of a row, takes both, so no row ends with an empty half.
 */
export function Bento({ items }: { items: readonly BentoItem[] }) {
  return packBento(items).map((row) => {
    const narrow = row.filter((c) => c.item.size === "narrow");
    const lone = narrow.length % 2 === 1 ? narrow.at(-1) : undefined;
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
