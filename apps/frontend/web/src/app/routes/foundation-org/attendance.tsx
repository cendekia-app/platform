import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { CoveragePage } from "~/features/attendance";

import { ForFoundation } from "../-for-foundation";

function CoverageRoute() {
  return (
    <ForFoundation title={m.coverage_title()}>
      {(foundation) => <CoveragePage foundation={foundation} />}
    </ForFoundation>
  );
}

export const Route = createFileRoute("/foundation-org/attendance")({ component: CoverageRoute });
