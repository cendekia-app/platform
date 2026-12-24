import { createActivation, type Agreement } from "@cendekia/api-client/entitlement";
import type { UnitSummary } from "@cendekia/api-client/org";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useState } from "react";

import { ConfirmAction } from "~/components/confirm-action";
import { writeOptions } from "~/lib/console-api";

/** Turns on the basic data of a school for as long as the licence runs; every other module needs it (0006 FR-004). */
export function TurnOnCore({
  unit,
  agreement,
  onClose,
}: {
  unit: UnitSummary;
  agreement: Agreement;
  onClose: () => void;
}) {
  const [key] = useState(() => crypto.randomUUID());
  const { startsOn, endsOn } = agreement;
  return (
    <ConfirmAction
      title={m.console_signup_core_title({ school: unit.name })}
      description={m.console_signup_core_about({
        from: formatDate(new Date(startsOn)),
        to: formatDate(new Date(endsOn)),
      })}
      confirm={m.console_signup_core_confirm()}
      tone="primary"
      send={() =>
        createActivation(
          agreement.id,
          { unitId: unit.id, module: "core", startsOn, endsOn },
          writeOptions(key),
        )
      }
      onClose={onClose}
    />
  );
}
