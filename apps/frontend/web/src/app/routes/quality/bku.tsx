import { createFileRoute } from "@tanstack/react-router";

import { CashBookPage } from "~/features/quality";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/quality/bku";
function CashBookRoute() {
  const canPlan = useCanWrite(path, "quality.grant.update");
  const canRecord = useCanWrite(path, "quality.grant.record");
  return <CashBookPage unit={useScopeUnit()} {...{ canPlan, canRecord }} />;
}
export const Route = createFileRoute("/quality/bku")({ component: CashBookRoute });
