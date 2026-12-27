import { Block } from "@cendekia/ui/components/page";
import { cn } from "@cendekia/ui/lib/utils";
import { Component, createRef, Fragment, type ReactNode } from "react";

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

const WANT = {
  2: { wide: 2, narrow: 1 },
  12: { wide: 8, narrow: 4 },
} as const;
const SPAN: Record<number, string> = {
  4: "@5xl:col-span-4",
  6: "@5xl:col-span-6",
  8: "@5xl:col-span-8",
  12: "@5xl:col-span-12",
};

/**
 * Packs cards into the available columns in declared order (spec 0031, FR-018). A card that does not fit starts
 * the next row. A row that comes up short widens its cards, so removing a card never leaves a hole.
 */
export function packBento(
  items: readonly BentoItem[],
  columns: keyof typeof WANT = 12,
): Placed[][] {
  const widths = WANT[columns];
  const rows: BentoItem[][] = [];
  let used: number = columns;
  for (const item of items) {
    const want = widths[item.size];
    if (used + want > columns) {
      rows.push([]);
      used = 0;
    }
    rows.at(-1)?.push(item);
    used += want;
  }
  return rows.map((row) => {
    const full = row.reduce((sum, it) => sum + widths[it.size], 0) === columns;
    return row.map((item) => ({ item, span: full ? widths[item.size] : columns / row.length }));
  });
}

type BentoProps = { items: readonly BentoItem[] };
type BentoFocus = { card: Element; following: HTMLElement[]; heading: HTMLElement | null };

const CONTROLS = "a[href], button, input:not([type=hidden]), select, textarea, summary, [tabindex]";

function sectionHeading(grid: HTMLElement) {
  const section = grid.closest("section");
  return (
    section?.querySelector<HTMLElement>(":scope > :is(h1, h2, h3, h4, h5, h6)") ??
    grid.closest("main")?.querySelector("h1") ??
    null
  );
}

function canReceiveTab(control: HTMLElement) {
  return (
    control.tabIndex >= 0 &&
    !control.matches(":disabled, [aria-disabled=true]") &&
    !control.closest("[hidden], [inert], [aria-hidden=true]") &&
    (control.checkVisibility?.({ visibilityProperty: true }) ?? true)
  );
}

/**
 * Keep tiles under one keyed grid so repacking does not remount a surviving tile. Plan tablet rows independently
 * so desktop row boundaries cannot split a tablet pair.
 */
export class Bento extends Component<BentoProps> {
  private grid = createRef<HTMLDivElement>();

  // Snapshot the departing card and its successors before React mutates the DOM.
  override getSnapshotBeforeUpdate(): BentoFocus | null {
    const grid = this.grid.current;
    const active = grid?.ownerDocument.activeElement;
    if (!grid || !active || !grid.contains(active)) return null;
    const card = Array.from(grid.children).find((tile) => tile.contains(active));
    if (!card) return null;
    const following = Array.from(grid.querySelectorAll<HTMLElement>(CONTROLS)).filter(
      (control) =>
        !card.contains(control) &&
        (card.compareDocumentPosition(control) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0,
    );
    return { card, following, heading: sectionHeading(grid) };
  }

  override componentDidUpdate(_previous: BentoProps, _state: unknown, focus: BentoFocus | null) {
    if (!focus || focus.card.isConnected) return;
    const document = focus.card.ownerDocument;
    if (document.activeElement !== document.body) return;
    for (const control of focus.following) {
      if (!this.grid.current?.contains(control) || !canReceiveTab(control)) continue;
      control.focus();
      if (document.activeElement === control) return;
    }
    if (focus.heading?.isConnected) {
      if (!focus.heading.hasAttribute("tabindex")) focus.heading.tabIndex = -1;
      focus.heading.focus();
    }
  }

  override render() {
    const items = this.props.items;
    if (!items.length) return null;

    // Both layouts preserve source order; each item occupies the same index in the two plans.
    const desktop = packBento(items).flat();
    const tablet = packBento(items, 2).flat();
    return (
      <Block ref={this.grid} className="grid gap-3 @3xl:grid-cols-2 @5xl:grid-cols-12">
        {desktop.map(({ item, span }, index) => (
          <Fragment key={item.key}>
            {item.render(cn(SPAN[span], tablet[index]?.span === 2 && "@3xl:col-span-2"))}
          </Fragment>
        ))}
      </Block>
    );
  }
}
