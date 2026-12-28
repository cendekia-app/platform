import type { PocketPupil } from "@cendekia/api-client/canteen";
import { m } from "@cendekia/i18n/messages";
import { useState } from "react";

import { DailyLimitFields, limitFrom, limitOf } from "~/components/forms/daily-limit-fields";
import { FormDialog } from "~/components/forms/form-sheet";

import { canteenApi } from "../hooks/canteen-api";

/** Sets the limit of one pupil on the guardian's word (0070 FR-003). */
export function LimitDialog({
  unit,
  pupil: { studentId, name, ownLimit },
  onSaved,
  onClose,
}: {
  unit: string;
  pupil: PocketPupil;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [limit, setLimit] = useState(limitFrom(ownLimit));
  return (
    <FormDialog
      title={m.cnt_limit_of({ name })}
      submit={m.pkt_limit_save()}
      send={async () => canteenApi.setLimit(unit, studentId, limitOf(limit).dailyLimit)}
      onSaved={() => onSaved(m.pkt_limit_saved())}
      onClose={onClose}
    >
      {(_, changed) => (
        <DailyLimitFields
          value={limit}
          none={m.pkt_limit_follow()}
          hint={m.cnt_limit_hint()}
          onChange={(next) => {
            setLimit(next);
            changed();
          }}
        />
      )}
    </FormDialog>
  );
}
