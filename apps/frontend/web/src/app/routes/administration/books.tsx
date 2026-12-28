import { createFileRoute } from "@tanstack/react-router";

import { RegisterPage } from "~/features/administration";
import { useIsReleased, useReadPermission, useScopeUnit } from "~/features/shell";

function BooksRoute() {
  const reads = useReadPermission("people.biodata.read");
  const released = useIsReleased("people.biodata");
  return <RegisterPage unit={useScopeUnit()} biodata={reads && released} />;
}
export const Route = createFileRoute("/administration/books")({ component: BooksRoute });
