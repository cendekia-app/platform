import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { SchoolsPage } from "~/features/foundation";

import { ForFoundation, useOpenSchool } from "../-for-foundation";

function InstitutionsRoute() {
  const open = useOpenSchool();
  return (
    <ForFoundation title={m.foundation_schools()}>
      {(foundation) => <SchoolsPage foundation={foundation} onOpen={open} />}
    </ForFoundation>
  );
}

export const Route = createFileRoute("/foundation-org/institutions")({
  component: InstitutionsRoute,
});
