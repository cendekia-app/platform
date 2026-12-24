import { createFileRoute } from "@tanstack/react-router";

import { LettersPage } from "~/features/administration";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/administration/letters";
function LettersRoute() {
  const can = {
    write: useCanWrite(path, "administration.letter.update"),
    approve: useCanWrite(path, "administration.letter.approve"),
  };
  return <LettersPage unit={useScopeUnit()} can={can} />;
}
export const Route = createFileRoute("/administration/letters")({ component: LettersRoute });
