import type { Graduation } from "@cendekia/api-client/administration";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import { ArrowUpIcon, PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";

import { officeApi } from "../hooks/office-api";
import { toForm, withSubjects, type SubjectLine } from "../model/marks";

const most = 40;
const blank = (): SubjectLine => ({ key: crypto.randomUUID(), name: "" });

/** The subjects of the transcript in the order it prints them. A renamed subject keeps its marks. */
export function SubjectsSheet({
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
  const [lines, edit] = useState<SubjectLine[]>(() =>
    g.subjects.length ? g.subjects.map((name, from) => ({ key: name, name, from })) : [blank()],
  );
  return (
    <FormDialog
      title={m.ofc_subjects()}
      description={m.ofc_subjects_about()}
      submit={m.ofc_save()}
      send={() => officeApi.saveGraduation(unit, g, withSubjects(toForm(g, {}), lines))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => {
        const change = (next: SubjectLine[]) => {
          changed();
          edit(next);
        };
        return (
          <div className="flex flex-col gap-2">
            {lines.map(({ key, name }, index) => {
              const number = formatNumber(index + 1);
              return (
                <div key={key} className="flex items-center gap-1">
                  <Input
                    className="flex-1"
                    aria-label={m.ofc_subject_n({ number })}
                    required
                    maxLength={100}
                    pattern=".*\S.*"
                    placeholder={m.ofc_subject_name_example()}
                    value={name}
                    onChange={(event) =>
                      change(
                        lines.map((one) =>
                          one.key === key ? { ...one, name: event.target.value } : one,
                        ),
                      )
                    }
                  />
                  <Button
                    type="button"
                    size="icon"
                    variant="ghost"
                    aria-label={m.ofc_subject_up({ number })}
                    disabled={index === 0}
                    onClick={() => {
                      const next = lines.filter((one) => one.key !== key);
                      const moved = lines[index];
                      if (moved) next.splice(index - 1, 0, moved);
                      change(next);
                    }}
                  >
                    <ArrowUpIcon aria-hidden />
                  </Button>
                  <Button
                    type="button"
                    size="icon"
                    variant="ghost"
                    aria-label={m.ofc_subject_remove({ number })}
                    onClick={() => change(lines.filter((one) => one.key !== key))}
                  >
                    <TrashIcon aria-hidden />
                  </Button>
                </div>
              );
            })}
            {lines.length < most && (
              <Button
                type="button"
                className="mt-1 self-start"
                onClick={() => change([...lines, blank()])}
              >
                <PlusIcon aria-hidden />
                {m.ofc_subject_add()}
              </Button>
            )}
          </div>
        );
      }}
    </FormDialog>
  );
}
