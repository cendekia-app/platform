import { createFileRoute } from "@tanstack/react-router";

import { JournalPage } from "~/features/accounting";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/accounting/journal";
function JournalRoute() {
  const can = {
    setUp: useCanWrite(path, "accounting.book.update"),
    record: useCanWrite(path, "accounting.entry.create"),
    close: useCanWrite(path, "accounting.month.close"),
    reopen: useCanWrite(path, "accounting.month.reopen"),
  };
  return <JournalPage unit={useScopeUnit()} can={can} />;
}
export const Route = createFileRoute("/accounting/journal")({ component: JournalRoute });
