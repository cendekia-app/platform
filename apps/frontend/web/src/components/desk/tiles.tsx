import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { cn } from "@cendekia/ui/lib/utils";
import { type ReactNode, useState } from "react";

/** What fits on the screen needs no search. */
const searchFrom = 13;

/** What a till sells, as large targets with a search over a long list. */
export function TileGrid({
  label,
  items,
  tileOf,
  children,
}: {
  label: string;
  items: readonly { key: string; name: string }[];
  tileOf: (key: string) => ReactNode;
  /** Tiles that stay whatever is searched for. */
  children?: ReactNode;
}) {
  const [text, setText] = useState("");
  const wanted = text.trim().toLowerCase();
  const shown = items.filter(({ name }) => name.toLowerCase().includes(wanted));
  return (
    <section aria-label={label} className="flex flex-col gap-3">
      {items.length >= searchFrom && (
        <Toolbar search={text} onSearch={setText} placeholder={m.cnt_find_item()} />
      )}
      {shown.length === 0 && items.length > 0 && (
        <output className="text-sm text-muted-foreground">{m.cnt_item_unknown()}</output>
      )}
      <div className="grid grid-cols-[repeat(auto-fill,minmax(8.5rem,1fr))] gap-2 md:grid-cols-[repeat(auto-fill,minmax(7rem,1fr))]">
        {shown.map(({ key }) => tileOf(key))}
        {children}
      </div>
    </section>
  );
}

/** One of them; every press adds one. */
export function Tile({
  label,
  picked = 0,
  disabled,
  onPress,
  children,
}: {
  label: string;
  /** How many are in the order. */
  picked?: number;
  disabled?: boolean;
  onPress: () => void;
  children: ReactNode;
}) {
  return (
    <button
      type="button"
      aria-label={label}
      disabled={disabled}
      onClick={onPress}
      className={cn(
        "relative flex min-h-21 flex-col justify-between gap-1.5 rounded-lg bg-card p-3 text-left text-sm shadow-control transition-shadow outline-none focus-visible:shadow-focus enabled:hover:shadow-control-hover enabled:active:translate-y-px disabled:bg-subtle disabled:text-muted-foreground",
        picked > 0 && "bg-primary-soft text-primary-ink shadow-selected *:first:pr-8",
      )}
    >
      {children}
      {picked > 0 && (
        <span className="absolute top-2 right-2 grid h-7 min-w-7 place-items-center rounded-full bg-primary px-1.5 text-sm font-semibold text-primary-foreground tabular">
          {formatNumber(picked)}
        </span>
      )}
    </button>
  );
}
