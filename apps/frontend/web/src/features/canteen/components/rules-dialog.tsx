import type { PocketRules } from "@cendekia/api-client/canteen";
import { m } from "@cendekia/i18n/messages";
import { useState } from "react";

import { DailyLimitFields, limitFrom, limitOf } from "~/components/forms/daily-limit-fields";
import { FormDialog } from "~/components/forms/form-sheet";

import { canteenApi } from "../hooks/canteen-api";
import { StaffPicker } from "./staff-picker";

/** The limit of the school for a day, and who keeps the money (0070 FR-001). */
export function RulesDialog({
  unit,
  rules,
  onSaved,
  onClose,
}: {
  unit: string;
  rules: PocketRules;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [limit, setLimit] = useState(limitFrom(rules.dailyLimit));
  const [keepers, setKeepers] = useState(rules.keepers);
  return (
    <FormDialog
      title={m.cnt_rules()}
      submit={m.cnt_rules_save()}
      send={async () =>
        canteenApi.saveRules(unit, rules.version, {
          ...limitOf(limit),
          keeperIds: keepers.map(({ id }) => id),
        })
      }
      onSaved={() => onSaved(m.cnt_rules_saved())}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          <DailyLimitFields
            value={limit}
            hint={m.cnt_rules_limit_hint()}
            onChange={(next) => {
              setLimit(next);
              changed();
            }}
          />
          <StaffPicker
            unit={unit}
            label={m.cnt_keepers()}
            hint={m.cnt_keepers_none()}
            picked={keepers}
            onChange={(next) => {
              setKeepers(next);
              changed();
            }}
          />
        </>
      )}
    </FormDialog>
  );
}
