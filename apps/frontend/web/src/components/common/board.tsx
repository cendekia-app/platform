import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Facts } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import { ArrowRightIcon } from "@heroicons/react/20/solid";
import { useContext, useState, type ReactNode } from "react";
import { toast } from "sonner";

import { WriteContext } from "./act-button";

export type BoardCard = {
  id: string;
  title: ReactNode;
  sub?: ReactNode;
  foot?: ReactNode;
  lead?: ReactNode;
  flag?: ReactNode;
};

export type BoardColumn = {
  title: string;
  hint?: string;
  cards: BoardCard[];
  accent?: boolean;
};

/**
 * Columns of cards for work that moves through stages (applicants, requests, maintenance). Columns
 * scroll sideways on phones and each card is a button so keyboard users can move through them.
 * A card opens its detail in a sheet where it can move between stages (with undo); callers with
 * their own detail pass `onOpen`.
 */
export function Board({
  columns: initial,
  onOpen,
  onMove,
  className,
}: {
  columns: BoardColumn[];
  onOpen?: (id: string) => void;
  onMove?: (cardId: string, fromColumn: number, toColumn: number) => void;
  className?: string;
}) {
  const [columns, setColumns] = useState(initial);
  const [prevInitial, setPrevInitial] = useState(initial);
  if (initial !== prevInitial) {
    setPrevInitial(initial);
    setColumns(initial);
  }

  const [openId, setOpenId] = useState<string | null>(null);
  const { readOnly } = useContext(WriteContext);
  const hinted = columns.some((c) => c.hint);
  const at = columns.findIndex((c) => c.cards.some((k) => k.id === openId));
  const card = at >= 0 ? columns[at]!.cards.find((k) => k.id === openId) : undefined;
  const next = at >= 0 && at < columns.length - 1 ? at + 1 : -1;

  const move = (to: number) => {
    if (!card || to === at || to < 0 || to >= columns.length) return;
    const before = columns;
    const from = at;
    setColumns((cs) =>
      cs.map((c, i) => {
        if (i === from) return { ...c, cards: c.cards.filter((k) => k.id !== card.id) };
        if (i === to) return { ...c, cards: [card, ...c.cards] };
        return c;
      }),
    );
    onMove?.(card.id, from, to);
    toast.success(`Dipindah ke ${columns[to]!.title}`, {
      action: {
        label: "Urungkan",
        onClick: () => {
          setColumns(before);
          onMove?.(card.id, to, from);
        },
      },
    });
  };

  return (
    <>
      <div
        className={cn(
          "-mx-4 scrollbar-none flex snap-x gap-3 overflow-x-auto px-4 pb-1 @lg:mx-0 @lg:px-0",
          className,
        )}
      >
        {columns.map((c) => (
          <BoardColumnView
            key={c.title}
            column={c}
            hinted={hinted}
            onCardClick={(id) => (onOpen ? onOpen(id) : setOpenId(id))}
          />
        ))}
      </div>

      <BoardDetailSheet
        card={card}
        columns={columns}
        at={at}
        next={next}
        readOnly={readOnly}
        onClose={() => setOpenId(null)}
        onMove={move}
      />
    </>
  );
}

function BoardColumnView({
  column: c,
  hinted,
  onCardClick,
}: {
  column: BoardColumn;
  hinted: boolean;
  onCardClick: (id: string) => void;
}) {
  return (
    <section
      aria-label={c.title}
      className="flex w-72 shrink-0 snap-start flex-col gap-2 rounded-2xl bg-subtle p-2 @5xl:w-auto @5xl:flex-1"
    >
      <header className="flex flex-col gap-0.5 px-2 pt-1.5 pb-1">
        <span className="flex items-center gap-2">
          <span
            aria-hidden
            className={cn(
              "size-2 shrink-0 rounded-full",
              c.accent ? "bg-primary" : "bg-faint-foreground/60",
            )}
          />
          <h3 className="truncate text-sm font-semibold">{c.title}</h3>
          <span className="text-sm text-faint-foreground tabular">{c.cards.length}</span>
        </span>
        {hinted && (
          <span className="min-h-4 truncate pl-4 text-xs text-faint-foreground">{c.hint}</span>
        )}
      </header>
      {c.cards.map((item) => (
        <button
          key={item.id}
          type="button"
          onClick={() => onCardClick(item.id)}
          className="flex flex-col gap-2 rounded-xl bg-card p-3 text-left text-sm shadow-card transition duration-200 outline-none hover:-translate-y-0.5 hover:shadow-raised focus-visible:ring-2 focus-visible:ring-ring"
        >
          <span className="flex items-start gap-2.5">
            {item.lead}
            <span className="min-w-0 flex-1">
              <span className="block font-medium">{item.title}</span>
              {item.sub && (
                <span className="mt-0.5 block text-xs text-muted-foreground">
                  <Facts>{item.sub}</Facts>
                </span>
              )}
            </span>
            {item.flag}
          </span>
          {item.foot && (
            <span className="flex flex-wrap items-center gap-1.5 border-t border-border pt-2 text-xs text-muted-foreground">
              {item.foot}
            </span>
          )}
        </button>
      ))}
      {c.cards.length === 0 && (
        <p className="rounded-xl border border-dashed border-border-strong px-3 py-6 text-center text-xs text-faint-foreground">
          Kosong
        </p>
      )}
    </section>
  );
}

function BoardDetailSheet({
  card,
  columns,
  at,
  next,
  readOnly,
  onClose,
  onMove,
}: {
  card?: BoardCard;
  columns: BoardColumn[];
  at: number;
  next: number;
  readOnly: boolean;
  onClose: () => void;
  onMove: (to: number) => void;
}) {
  return (
    <Sheet open={!!card} onOpenChange={(o) => !o && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{card?.title ?? ""}</SheetTitle>
          {card?.sub && (
            <SheetDescription>
              <Facts>{card.sub}</Facts>
            </SheetDescription>
          )}
        </SheetHeader>
        <SheetBody className="flex flex-col gap-4 p-5">
          {card?.foot && (
            <div className="flex flex-wrap items-center gap-1.5 text-sm text-muted-foreground">
              {card.foot}
            </div>
          )}
          {at >= 0 && (
            <Field label="Tahap">
              {readOnly ? (
                <span className="text-sm">{columns[at]?.title}</span>
              ) : (
                <Select
                  aria-label="Tahap"
                  value={String(at)}
                  onValueChange={(v) => onMove(Number(v))}
                  options={columns.map((c, i) => ({ value: String(i), label: c.title }))}
                />
              )}
            </Field>
          )}
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" onClick={onClose}>
            Tutup
          </Button>
          {!readOnly && next >= 0 && (
            <Button
              variant="primary"
              className="sm:ml-auto"
              onClick={() => {
                onMove(next);
                onClose();
              }}
            >
              <ArrowRightIcon aria-hidden />
              Pindah ke {columns[next]!.title}
            </Button>
          )}
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
