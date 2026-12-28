import { createFileRoute } from "@tanstack/react-router";

import { NumberingPage } from "~/features/settings";
import { useCanAct } from "~/features/shell";

const NumberingRoute = () => (
  <NumberingPage canEdit={useCanAct("/configuration/numbering", "setting.numbering.update")} />
);

export const Route = createFileRoute("/configuration/numbering")({ component: NumberingRoute });
