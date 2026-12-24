import type { Club } from "@cendekia/api-client/affairs";
import { m } from "@cendekia/i18n/messages";
import { useState } from "react";

import { FormSheet } from "~/components/forms/form-sheet";

import { affairsApi } from "../hooks/affairs-api";
import { PupilsField } from "./pupil-fields";

export function MembersSheet({
  unit,
  club,
  onSaved,
  onClose,
}: {
  unit: string;
  club: Club;
  onSaved: (club: Club) => void;
  onClose: () => void;
}) {
  const [ids, choose] = useState(() => club.members.map(({ pupil }) => pupil.id));
  return (
    <FormSheet
      title={m.aff_members_set()}
      submit={m.aff_members_save()}
      send={() => affairsApi.saveMembers(unit, club, ids)}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <PupilsField
          unit={unit}
          value={ids}
          onChange={(next) => {
            changed();
            choose(next);
          }}
        />
      )}
    </FormSheet>
  );
}
