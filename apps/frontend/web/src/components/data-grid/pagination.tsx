import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { cn } from "@cendekia/ui/lib/utils";
import { ChevronLeftIcon, ChevronRightIcon } from "@heroicons/react/20/solid";

/** Table footer: "Menampilkan x dari y" on the left, compact page buttons on the right. */
export function Pagination({
  page,
  pages,
  onPage,
  shown,
  total,
  className,
}: {
  page: number;
  pages: number;
  onPage: (p: number) => void;
  shown: number;
  total: number;
  className?: string;
}) {
  const list = pageWindow(page, pages);
  return (
    <div
      className={cn(
        "flex items-center justify-between gap-3 border-t px-4 py-2.5 text-xs text-muted-foreground",
        className,
      )}
    >
      <span>
        {m.kit_page_showing()} <span className="tabular font-medium text-foreground">{shown}</span>{" "}
        {m.kit_page_of()} <span className="tabular">{total}</span>
      </span>
      <div className="flex items-center gap-1">
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label={m.kit_page_previous()}
          disabled={page <= 1}
          onClick={() => onPage(page - 1)}
        >
          <ChevronLeftIcon />
        </Button>
        {list.map((p) =>
          p < 0 ? (
            <span key={p} className="px-1 text-faint-foreground">
              …
            </span>
          ) : (
            <button
              key={p}
              type="button"
              onClick={() => onPage(p)}
              aria-current={p === page ? "page" : undefined}
              aria-label={m.kit_page_number({ page: p })}
              className={cn(
                "tabular grid size-7 place-items-center rounded-sm transition-control outline-none focus-visible:shadow-focus active:translate-y-px",
                p === page
                  ? "bg-card font-medium text-foreground shadow-raised"
                  : "hover:bg-muted hover:text-foreground",
              )}
            >
              {p}
            </button>
          ),
        )}
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label={m.kit_page_next()}
          disabled={page >= pages}
          onClick={() => onPage(page + 1)}
        >
          <ChevronRightIcon />
        </Button>
      </div>
    </div>
  );
}

/**
 * Up to five page buttons that always include the current page: every page when there are five or fewer, else the
 * first, the last and the current page's neighbours, with -1 and -2 marking the gaps ("1 2 3 … 7", "1 … 4 … 7", "1 … 5 6 7").
 */
export function pageWindow(page: number, pages: number): number[] {
  if (pages <= 5) return Array.from({ length: pages }, (_, i) => i + 1);
  if (page <= 3) return [1, 2, 3, -2, pages];
  if (page >= pages - 2) return [1, -1, pages - 2, pages - 1, pages];
  return [1, -1, page, -2, pages];
}
