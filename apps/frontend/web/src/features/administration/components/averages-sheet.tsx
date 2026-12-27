import type { Graduation, ReportAverages } from "@cendekia/api-client/administration";
import { m } from "@cendekia/i18n/messages";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Check } from "~/components/forms/check";
import { CheckList } from "~/components/forms/check-list";
import { FormDialog } from "~/components/forms/form-sheet";

import { keys, officeApi } from "../hooks/office-api";
import { toForm, withAverages } from "../model/marks";

/** Fills marks with the average of every issued report card. */
export function AveragesSheet({
  unit,
  g,
  onSaved,
  onClose,
}: {
  unit: string;
  g: Graduation;
  onSaved: (g: Graduation) => void;
  onClose: () => void;
}) {
  const query = useQuery({
    queryKey: keys.averages(unit, g.id),
    queryFn: () => officeApi.averages(unit, g.id),
    gcTime: 0,
  });
  const [picked, pick] = useState<readonly string[]>();
  const [replace, setReplace] = useState(false);
  const chosen = picked ?? query.data?.subjects ?? [];
  const send = async (averages: ReportAverages | undefined) => {
    if (!averages || !chosen.length) throw new FormError(m.ofc_pick_subject());
    return officeApi.saveGraduation(
      unit,
      g,
      withAverages(toForm(g, {}), averages, chosen, replace),
    );
  };
  return (
    <FormDialog
      wide
      title={m.ofc_fill()}
      description={m.ofc_fill_about()}
      submit={m.ofc_fill_do()}
      send={() => send(query.data)}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <ListState
          query={query}
          explain={errorMessage}
          empty={
            query.data?.subjects.length === 0 ? (
              <EmptyState title={m.ofc_fill_none()} description={m.ofc_fill_none_hint()} />
            ) : undefined
          }
        >
          {({ subjects }) => (
            <>
              <CheckList
                label={m.ofc_subjects()}
                options={subjects.map((name) => ({ value: name, label: name }))}
                value={chosen}
                onChange={(next) => {
                  changed();
                  pick(subjects.filter((name) => next.includes(name)));
                }}
              />
              <Check
                label={m.ofc_fill_replace()}
                checked={replace}
                onChange={(next) => {
                  changed();
                  setReplace(next);
                }}
              />
            </>
          )}
        </ListState>
      )}
    </FormDialog>
  );
}
