import type { AdmittedResult, AdmittedRow, Intake } from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage, FormError } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";

import { admissionApi, keys } from "../hooks/admission-api";
import { day } from "../model/intake";

/** The server takes this many at once. */
const most = 100;

/**
 * Makes students of the families that re-registered. A child the school may already have waits until the operator says it
 * is another one; that child never holds back the rest.
 */
export function EnrolSheet({
  unit,
  wave,
  onSaved,
  onClose,
}: {
  unit: string;
  wave: Intake;
  onSaved: (wave: Intake) => void;
  onClose: () => void;
}) {
  const query = useQuery({
    queryKey: [...keys.inside(unit, wave.id), "accepted"],
    queryFn: () => admissionApi.everyone(unit, wave.id, "accepted"),
    gcTime: 0,
  });
  const [left, setLeft] = useState<ReadonlySet<string>>(new Set());
  const [sure, setSure] = useState<ReadonlySet<string>>(new Set());
  const [refused, setRefused] = useState<ReadonlyMap<string, AdmittedRow>>(new Map());
  const rows = query.data ?? [];
  const chosen = rows.filter(({ id }) => !left.has(id));
  const finish = ({ intake, rows: results }: AdmittedResult) => {
    const made = results.filter(({ studentId }) => studentId).length;
    const wrong = results.filter(({ studentId }) => !studentId);
    onSaved(intake);
    if (made) toast.success(m.adm_enrolled({ count: formatNumber(made) }));
    if (!wrong.length && results.length === rows.length) onClose();
    setRefused(new Map(wrong.map((row) => [row.applicationId, row])));
    // Whoever still needs an answer from the operator is left out until they give it.
    setLeft(new Set([...left, ...wrong.map(({ applicationId }) => applicationId)]));
  };
  return (
    <FormDialog
      wide
      title={m.adm_enrol()}
      description={m.adm_enrol_about()}
      submit={
        chosen.length
          ? m.adm_enrol_submit({ count: formatNumber(Math.min(chosen.length, most)) })
          : m.adm_enrol()
      }
      send={async () => {
        const ids = chosen.slice(0, most).map(({ id }) => id);
        if (!ids.length) throw new FormError(m.adm_enrol_nobody());
        return admissionApi.enrol(unit, wave, {
          applicationIds: ids,
          confirmedIds: ids.filter((id) => sure.has(id)),
        });
      }}
      onSaved={finish}
      onClose={onClose}
    >
      {(_, changed) => {
        const toggle = (id: string, on: boolean) => {
          changed();
          const next = new Set(left);
          if (on) next.delete(id);
          else next.add(id);
          setLeft(next);
        };
        const confirm = (id: string, on: boolean) => {
          const next = new Set(sure);
          if (on) next.add(id);
          else next.delete(id);
          setSure(next);
          toggle(id, on);
        };
        return (
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data?.length === 0 ? (
                <p className="text-sm text-muted-foreground">{m.adm_enrol_empty()}</p>
              ) : undefined
            }
          >
            {(all) => (
              <ul className="divide-y rounded-lg border text-sm">
                {all.map((row) => {
                  const problem = refused.get(row.id);
                  const twin = problem?.problem === "possible-duplicate";
                  return (
                    <li key={row.id} className="px-4 py-1">
                      <label className="flex min-h-11 cursor-pointer items-center gap-3">
                        <Checkbox
                          checked={!left.has(row.id)}
                          disabled={twin && !sure.has(row.id)}
                          onCheckedChange={(on) => toggle(row.id, on === true)}
                        />
                        <span className="min-w-0 flex-1">
                          <span className="block truncate font-medium">{row.name}</span>
                          {!!row.unfinished && (
                            <span className="block text-warning-ink">
                              {m.adm_reregister_open({ count: row.unfinished })}
                            </span>
                          )}
                        </span>
                        <span className="shrink-0 text-muted-foreground tabular">
                          {row.birthDate && day(row.birthDate)}
                        </span>
                      </label>
                      {problem && (
                        <p role="alert" className="pb-2.5 pl-7.5 text-destructive-ink">
                          {problem.message ?? m.error_unexpected()}
                        </p>
                      )}
                      {twin && (
                        <label className="mb-2 ml-7.5 flex min-h-11 cursor-pointer items-center gap-3">
                          <Checkbox
                            checked={sure.has(row.id)}
                            onCheckedChange={(on) => confirm(row.id, on === true)}
                          />
                          {m.adm_enrol_other_child()}
                        </label>
                      )}
                    </li>
                  );
                })}
              </ul>
            )}
          </ListState>
        );
      }}
    </FormDialog>
  );
}
