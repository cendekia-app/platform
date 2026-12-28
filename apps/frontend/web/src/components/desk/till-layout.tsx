import { ActionDock } from "@cendekia/ui/components/action-dock";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { type ReactNode, useEffect, useRef, useState } from "react";

/** From here both panes fit; the same width as `@2xl` below. */
const twoPanes = 672;

/**
 * A till laid out as tills are everywhere (0070 UX-002): the goods on the left, and the order on the right with its
 * total and button always in the same corner. Without room for two panes the goods fill the page, and the order opens from
 * a bar that stays in view. The panes scroll by themselves, so the page around them stands still.
 */
export function TillLayout({
  title,
  about,
  goods,
  order,
  bar,
  open,
  onOpenChange,
}: {
  /** Names the order. */
  title: string;
  /** Says for a screen reader what to do in the order when it opens over the goods. */
  about: string;
  goods: ReactNode;
  /** A `TillOrder`. */
  order: ReactNode;
  /** What stays in view under the goods when the order has no pane of its own. */
  bar: ReactNode;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const frame = useRef<HTMLDivElement>(null);
  // Unknown until it is measured, so that no order opens over a pane that already shows it.
  const [narrow, setNarrow] = useState(typeof ResizeObserver === "undefined");
  useEffect(() => {
    if (!frame.current || typeof ResizeObserver === "undefined") return undefined;
    const observer = new ResizeObserver(([entry]) => {
      if (entry) setNarrow(entry.contentRect.width < twoPanes);
    });
    observer.observe(frame.current);
    return () => observer.disconnect();
  }, []);
  return (
    <>
      <div
        ref={frame}
        className="flex flex-1 flex-col @2xl:grid @2xl:min-h-112 @2xl:basis-0 @2xl:grid-cols-[minmax(0,1fr)_20rem] @2xl:grid-rows-[minmax(0,1fr)] @2xl:gap-3 @5xl:grid-cols-[minmax(0,1fr)_24rem]"
      >
        {/* The padding leaves room for shadows and focus rings, which a scroller cuts off. */}
        <div className="@container min-w-0 @2xl:-m-1 @2xl:overflow-y-auto @2xl:overscroll-contain @2xl:p-1">
          {goods}
        </div>
        <section
          aria-label={title}
          className="hidden min-h-0 flex-col rounded-xl bg-card shadow-card @2xl:flex"
        >
          <h2 className="px-5 pt-4 font-semibold">{title}</h2>
          {order}
        </section>
      </div>
      {bar && (
        <ActionDock className="-mx-4 -mb-4 sm:-mx-6 sm:-mb-6 sm:flex @2xl:hidden">
          <div className="flex flex-col sm:px-2">{bar}</div>
        </ActionDock>
      )}
      <Sheet open={open && narrow} onOpenChange={onOpenChange}>
        <SheetContent>
          <SheetHeader>
            <SheetTitle>{title}</SheetTitle>
            <SheetDescription className="sr-only">{about}</SheetDescription>
          </SheetHeader>
          {order}
        </SheetContent>
      </Sheet>
    </>
  );
}

/** The order itself: who it is for, what is in it, and the total with the button that closes it. */
export const TillOrder = ({
  buyer,
  total,
  children,
}: {
  buyer: ReactNode;
  total: ReactNode;
  children: ReactNode;
}) => (
  <>
    <div className="border-b px-5 pt-3 pb-4">{buyer}</div>
    <div className="min-h-32 flex-1 overflow-y-auto overscroll-contain px-5 py-3">{children}</div>
    <div className="flex flex-col gap-3 border-t p-5 pt-4">{total}</div>
  </>
);
