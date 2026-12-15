import { m } from "@cendekia/i18n/messages";
import { ExclamationTriangleIcon } from "@heroicons/react/20/solid";
import type { ReactNode } from "react";

import { Button } from "./button";
import { Skeleton } from "./skeleton";

/** Rows of skeleton cells shaped like a labelled list, shown while a list loads. */
export function ListLoading({ rows = 6, columns = 4 }: { rows?: number; columns?: number }) {
  return (
    <div aria-busy className="flex flex-col gap-1 p-3">
      {Array.from({ length: rows }, (_row, r) => (
        <div key={r} className="flex items-center gap-4 px-2.5 py-2.5">
          <Skeleton className="size-8 rounded-md" />
          <Skeleton className="h-3.5 flex-1" />
          {Array.from({ length: columns - 1 }, (_cell, c) => (
            <Skeleton key={c} className="hidden h-3.5 w-20 @xl:block" />
          ))}
        </div>
      ))}
    </div>
  );
}

/** A failed load keeps the page and offers a retry in place. */
export function ListError({
  onRetry,
  message = m.list_error(),
}: {
  onRetry: () => void;
  message?: ReactNode;
}) {
  return (
    <div role="alert" className="flex flex-col items-center gap-3 px-4 py-12 text-center">
      <span className="grid size-10 place-items-center rounded-lg bg-destructive-soft text-destructive-ink [&_svg]:size-5">
        <ExclamationTriangleIcon />
      </span>
      <p className="text-sm text-muted-foreground">{message}</p>
      <Button onClick={onRetry}>{m.list_retry()}</Button>
    </div>
  );
}
