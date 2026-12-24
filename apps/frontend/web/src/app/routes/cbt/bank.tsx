import { createFileRoute } from "@tanstack/react-router";

import { BankPage } from "~/features/exams";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/cbt/bank";
function BankRoute() {
  return <BankPage unit={useScopeUnit()} canWrite={useCanWrite(path, "exam.question.update")} />;
}
export const Route = createFileRoute("/cbt/bank")({ component: BankRoute });
