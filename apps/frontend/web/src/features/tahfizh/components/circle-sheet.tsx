import type { Halaqah } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ClassPupils } from "~/components/directory/class-pupils";
import { ListState } from "~/components/directory/directory-card";
import { AskDialog } from "~/components/forms/ask-dialog";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { keys, tahfizhApi } from "../hooks/tahfizh-api";
import { circleOf } from "../model/membership";

/** Makes a circle or changes one. Its pupils may come from several classes. */
export function CircleSheet({
  unit,
  circle,
  others,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  circle?: Halaqah;
  /** The other circles, to say whom this one takes over. */
  others: readonly Halaqah[];
  today: string;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [picked, pick] = useState<readonly string[]>(circle?.pupils.map(({ id }) => id) ?? []);
  const [closing, close] = useState(false);
  const staff = useQuery({ queryKey: keys.staff(unit), queryFn: () => tahfizhApi.staff(unit) });
  const send = (key: string, form: FormData) =>
    tahfizhApi.save(
      unit,
      key,
      { name: formText(form, "name"), staffId: formText(form, "staffId"), studentIds: [...picked] },
      circle,
    );
  return (
    <FormDialog
      title={circle ? m.hlq_change() : m.hlq_new()}
      submit={circle ? m.hlq_change() : m.hlq_new()}
      send={send}
      onSaved={() => onSaved(m.hlq_saved())}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.hlq_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={100}
              pattern=".*\S.*"
              placeholder={m.hlq_name_example()}
              defaultValue={circle?.name}
            />
          </Field>
          <ListState query={staff} explain={errorMessage}>
            {(rows) => (
              <Field label={m.hlq_teacher()} error={errors.staffId}>
                <SearchSelect
                  name="staffId"
                  required
                  placeholder={m.hlq_teacher_pick()}
                  defaultValue={circle?.staffId}
                  onValueChange={changed}
                  options={rows.map(({ id, fullName }) => ({ value: id, label: fullName }))}
                />
              </Field>
            )}
          </ListState>
          <ClassPupils
            unit={unit}
            today={today}
            hint={m.hlq_move_hint()}
            nameOf={({ studentId, studentName }) => {
              const other = circleOf(others, studentId);
              return other
                ? m.hlq_in_other({ name: studentName, circle: other.name })
                : studentName;
            }}
            value={picked}
            onChange={(next) => {
              pick(next);
              changed();
            }}
          />
          <output className="text-sm font-medium tabular">
            {m.hlq_picked({ count: formatNumber(picked.length) })}
          </output>
          {circle && (
            <Button
              variant="ghost"
              className="self-start pointer-coarse:min-h-11"
              onClick={() => close(true)}
            >
              {m.hlq_close()}
            </Button>
          )}
          {circle && closing && (
            <AskDialog
              title={m.hlq_close_ask()}
              about={m.hlq_close_about()}
              action={m.hlq_close()}
              send={() => tahfizhApi.close(unit, circle)}
              onDone={() => onSaved(m.hlq_closed())}
              onClose={() => close(false)}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}
