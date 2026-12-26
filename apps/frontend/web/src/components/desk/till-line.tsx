import { formatRupiah } from "@cendekia/i18n";
import type { ReactNode } from "react";

/** One thing in an order, with the control that changes how many. */
export const TillLine = ({
  name,
  amount,
  children,
}: {
  name: string;
  amount: number;
  children: ReactNode;
}) => (
  <li className="flex min-h-14 items-center justify-between gap-3 py-2 text-sm">
    <span className="min-w-0">
      <span className="block font-medium wrap-anywhere">{name}</span>
      <span className="text-muted-foreground tabular">{formatRupiah(amount)}</span>
    </span>
    {children}
  </li>
);
