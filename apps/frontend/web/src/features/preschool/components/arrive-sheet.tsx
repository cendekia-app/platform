import type { GatePupil } from "@cendekia/api-client/preschool";
import { m } from "@cendekia/i18n/messages";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { CheckList } from "~/components/forms/check-list";
import { FormDialog } from "~/components/forms/form-sheet";

import { preschoolApi } from "../hooks/preschool-api";

/** Everybody who came in together, in one go. */
export function ArriveSheet({
  unit,
  group,
  waiting,
  onDone,
  onClose,
}: {
  unit: string;
  group: string;
  waiting: readonly GatePupil[];
  onDone: (count: number) => void;
  onClose: () => void;
}) {
  const [picked, pick] = useState<string[]>([]);
  return (
    <FormDialog
      title={m.gate_arrive()}
      description={m.gate_arrive_hint()}
      submit={m.gate_arrive()}
      send={async (key) => {
        if (picked.length === 0) throw new FormError(m.gate_arrive_needed());
        await preschoolApi.arrive(unit, key, group, picked);
        return picked.length;
      }}
      onSaved={onDone}
      onClose={onClose}
    >
      {(_, changed) => (
        <CheckList
          label={m.gate_waiting()}
          options={waiting.map(({ studentId, studentName }) => ({
            value: studentId,
            label: studentName,
          }))}
          value={picked}
          onChange={(next) => {
            pick(next);
            changed();
          }}
        />
      )}
    </FormDialog>
  );
}
