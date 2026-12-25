import { createFileRoute } from "@tanstack/react-router";

import { StatementsPage } from "~/features/accounting";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/accounting/statements";
const StatementsRoute = () => (
  <StatementsPage unit={useScopeUnit()} canSetUp={useCanWrite(path, "accounting.book.update")} />
);
export const Route = createFileRoute("/accounting/statements")({ component: StatementsRoute });
