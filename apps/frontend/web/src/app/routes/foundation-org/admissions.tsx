import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { FoundationAdmissions } from "~/features/admission";

import { ForFoundation } from "../-for-foundation";

export const Route = createFileRoute("/foundation-org/admissions")({
  component: () => (
    <ForFoundation title={m.central_title()}>
      {(foundation) => <FoundationAdmissions foundation={foundation} />}
    </ForFoundation>
  ),
});
