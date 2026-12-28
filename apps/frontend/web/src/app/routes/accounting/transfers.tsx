import { createFileRoute } from "@tanstack/react-router";

import { TransfersPage } from "~/features/accounting";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/accounting/transfers";
function TransfersRoute() {
  const can = {
    ask: useCanWrite(path, "accounting.book.update"),
    record: useCanWrite(path, "accounting.entry.create"),
  };
  return <TransfersPage unit={useScopeUnit()} can={can} />;
}
export const Route = createFileRoute("/accounting/transfers")({ component: TransfersRoute });
