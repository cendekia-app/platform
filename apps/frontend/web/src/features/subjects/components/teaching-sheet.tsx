import type { ClassTeaching } from "@cendekia/api-client/academic";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";

import { keys, subjectsApi } from "../hooks/subjects-api";
import { postsOf, toItems, type Posts } from "../model/subject";

const nobody = "none";

/** Every subject in use with a teacher for this class. A parallel class can lend its whole list. */
export function TeachingSheet({
  unit,
  year,
  row,
  others,
  onSaved,
  onClose,
}: {
  unit: string;
  year: string;
  row: ClassTeaching;
  others: ClassTeaching[];
  onSaved: (saved: ClassTeaching) => void;
  onClose: () => void;
}) {
  const [posts, setPosts] = useState<Posts>(() => postsOf(row));
  const choices = useQuery({
    queryKey: [...keys.subjects(unit), "staff"],
    queryFn: async () => {
      const [subjects, staff] = await Promise.all([
        subjectsApi.list(unit),
        subjectsApi.staff(unit),
      ]);
      return { subjects, staff };
    },
  });
  const subjects = (choices.data?.subjects ?? []).filter(({ archived }) => !archived);
  return (
    <FormDialog
      wide
      title={m.tch_sheet({ name: row.classGroupName })}
      description={m.tch_sheet_about()}
      submit={m.sub_save()}
      send={() => subjectsApi.saveTeaching(unit, year, row, toItems(posts, subjects))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <ListState
          query={choices}
          explain={errorMessage}
          empty={
            choices.data && !subjects.length ? (
              <p className="text-sm text-muted-foreground">{m.tch_no_subjects()}</p>
            ) : undefined
          }
        >
          {({ staff }) => (
            <>
              {others.length > 0 && (
                <Field label={m.tch_copy()}>
                  <Select
                    placeholder={m.tch_copy_pick()}
                    value=""
                    onValueChange={(from) => {
                      const other = others.find(({ classGroupId }) => classGroupId === from);
                      if (!other) return;
                      changed();
                      setPosts(postsOf(other));
                    }}
                    options={others.map(({ classGroupId, classGroupName }) => ({
                      value: classGroupId,
                      label: classGroupName,
                    }))}
                  />
                </Field>
              )}
              <ul className="@container flex flex-col divide-y border-y">
                {subjects.map((subject) => {
                  const staffId = posts[subject.id];
                  const known = !staffId || staff.some((person) => person.id === staffId);
                  return (
                    <li
                      key={subject.id}
                      className="flex flex-col gap-2 py-3 text-sm @md:flex-row @md:items-center @md:gap-4"
                    >
                      <span className="min-w-0 flex-1 font-medium">{subject.name}</span>
                      <Select
                        aria-label={m.tch_teacher_of({ subject: subject.name })}
                        className="@md:w-64"
                        value={staffId || nobody}
                        onValueChange={(next) => {
                          changed();
                          setPosts({ ...posts, [subject.id]: next === nobody ? "" : next });
                        }}
                        options={[
                          { value: nobody, label: m.tch_not_taught() },
                          ...(known ? [] : [{ value: staffId, label: m.tch_gone() }]),
                          ...staff.map((person) => ({ value: person.id, label: person.name })),
                        ]}
                      />
                    </li>
                  );
                })}
              </ul>
            </>
          )}
        </ListState>
      )}
    </FormDialog>
  );
}
