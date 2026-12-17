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
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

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

function BoardColumnLane({
  column,
  hinted,
  onSelect,
}: {
  column: BoardColumn;
  hinted: boolean;
  onSelect: (id: string) => void;
}) {
  return (
    <section
      aria-label={column.title}
      className="flex w-72 shrink-0 snap-start flex-col gap-2 rounded-2xl bg-subtle p-2 @5xl:w-auto @5xl:flex-1"
    >
      <header className="flex flex-col gap-0.5 px-2 pt-1.5 pb-1">
        <span className="flex items-center gap-2">
          <span
            aria-hidden="true"
            className={cn(
              "size-2 shrink-0 rounded-full",
              column.accent ? "bg-primary" : "bg-faint-foreground/60",
            )}
          />
          <h3 className="truncate text-sm font-semibold">{column.title}</h3>
          <span className="text-sm text-faint-foreground tabular">{column.cards.length}</span>
        </span>
        {hinted && (
          <span className="min-h-4 truncate pl-4 text-xs text-faint-foreground">{column.hint}</span>
        )}
      </header>
      {column.cards.map((card) => (
        <button
          key={card.id}
          type="button"
          onClick={() => onSelect(card.id)}
          className="flex flex-col gap-2 rounded-xl bg-card p-3 text-left text-sm shadow-card transition duration-200 outline-none hover:-translate-y-0.5 hover:shadow-raised focus-visible:ring-2 focus-visible:ring-ring"
        >
          <span className="flex items-start gap-2.5">
            {card.lead}
            <span className="min-w-0 flex-1">
              <span className="block font-medium">{card.title}</span>
              {card.sub && (
                <span className="mt-0.5 block text-xs text-muted-foreground">
                  <Facts>{card.sub}</Facts>
                </span>
              )}
            </span>
            {card.flag}
          </span>
          {card.foot && (
            <span className="flex flex-wrap items-center gap-1.5 border-t border-border pt-2 text-xs text-muted-foreground">
              {card.foot}
            </span>
          )}
        </button>
      ))}
      {column.cards.length === 0 && (
        <p className="rounded-xl border border-dashed border-border-strong px-3 py-6 text-center text-xs text-faint-foreground">
          Kosong
        </p>
      )}
    </section>
  );
}

function BoardDetailSheet({
  columns,
  at,
  card,
  readOnly,
  onClose,
  onMove,
}: {
  columns: BoardColumn[];
  at: number;
  card: BoardCard | undefined;
  readOnly?: boolean;
  onClose: () => void;
  onMove: (to: number) => void;
}) {
  const currentColumn = at >= 0 ? columns[at] : undefined;
  const next = at >= 0 && at < columns.length - 1 ? at + 1 : -1;
  const nextColumn = next >= 0 ? columns[next] : undefined;

  return (
    <Sheet open={Boolean(card)} onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{card?.title ?? ""}</SheetTitle>
          {card?.sub && (
            <SheetDescription>
              <Facts>{card.sub}</Facts>
            </SheetDescription>
          )}
        </SheetHeader>
        <SheetBody>
          {card && currentColumn && (
            <div className="flex flex-col gap-4">
              {card.foot && (
                <div className="flex flex-wrap items-center gap-1.5 text-sm text-muted-foreground">
                  {card.foot}
                </div>
              )}
              <Field label="Tahap">
                {readOnly ? (
                  <span className="text-sm">{currentColumn.title}</span>
                ) : (
                  <Select
                    aria-label="Tahap"
                    value={String(at)}
                    onValueChange={(v) => onMove(Number(v))}
                    options={columns.map((c, index) => ({
                      value: String(index),
                      label: c.title,
                    }))}
                  />
                )}
              </Field>
            </div>
          )}
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" onClick={onClose}>
            Tutup
          </Button>
          {!readOnly && nextColumn && (
            <Button
              variant="primary"
              className="ml-auto"
              onClick={() => {
                onMove(next);
                onClose();
              }}
            >
              <ArrowRightIcon />
              Pindah ke {nextColumn.title}
            </Button>
          )}
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

/**
 * Columns of cards for work that moves through stages (serah terima, tugas, verifikasi). Columns scroll sideways on
 * phones and each card is a button, so the board works by keyboard as well. A card opens its detail in a sheet, where
 * the person moves it to another stage; the board keeps the move (with undo). A caller with its own detail passes `onOpen`.
 */
export function Board({
  columns: initial,
  onOpen,
  onMove,
  readOnly,
  className,
}: {
  columns: BoardColumn[];
  onOpen?: (id: string) => void;
  onMove?: (cardId: string, fromColumn: number, toColumn: number) => void;
  readOnly?: boolean;
  className?: string;
}) {
  const [columns, setColumns] = useState(initial);
  const [openId, setOpenId] = useState<string | null>(null);

  const hinted = columns.some((c) => Boolean(c.hint));
  const at = columns.findIndex((c) => c.cards.some((k) => k.id === openId));
  const card = at >= 0 ? columns[at]?.cards.find((k) => k.id === openId) : undefined;

  const move = (to: number) => {
    const target = columns[to];
    if (!card || !target || to === at) return;
    const before = columns;
    setColumns((cs) =>
      cs.map((c, index) => {
        if (index === at) return { ...c, cards: c.cards.filter((k) => k.id !== card.id) };
        if (index === to) return { ...c, cards: [card, ...c.cards] };
        return c;
      }),
    );
    onMove?.(card.id, at, to);
    toast.success(`Dipindah ke ${target.title}`, {
      action: { label: "Urungkan", onClick: () => setColumns(before) },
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
        {columns.map((column) => (
          <BoardColumnLane
            key={column.title}
            column={column}
            hinted={hinted}
            onSelect={(id) => (onOpen ? onOpen(id) : setOpenId(id))}
          />
        ))}
      </div>
      <BoardDetailSheet
        columns={columns}
        at={at}
        card={card}
        readOnly={readOnly}
        onClose={() => setOpenId(null)}
        onMove={move}
      />
    </>
  );
}
