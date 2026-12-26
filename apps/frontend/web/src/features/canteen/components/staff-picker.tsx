import type { PocketStaff } from "@cendekia/api-client/canteen";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { XIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { canteenApi, keys } from "../hooks/canteen-api";

/** Names several members of staff, one search after the other. */
export function StaffPicker({
  unit,
  label,
  hint,
  picked,
  onChange,
}: {
  unit: string;
  label: string;
  hint: string;
  picked: readonly PocketStaff[];
  onChange: (picked: PocketStaff[]) => void;
}) {
  const staff = useQuery({ queryKey: keys.staff(unit), queryFn: () => canteenApi.staff(unit) });
  return (
    <ListState query={staff} explain={errorMessage}>
      {({ items }) => (
        <div className="flex min-w-0 flex-col gap-2">
          <Field label={label} hint={picked.length === 0 && hint}>
            <SearchSelect
              // A new field after each name, so that it is empty again.
              key={picked.length}
              placeholder={m.cnt_staff_add()}
              onValueChange={(id) => {
                const added = items.find((one) => one.id === id);
                if (added) onChange([...picked, added]);
              }}
              options={items
                .filter(({ id }) => !picked.some((one) => one.id === id))
                .map(({ id, name }) => ({ value: id, label: name }))}
            />
          </Field>
          {picked.length > 0 && (
            <ul className="divide-y rounded-lg px-3 ring-hairline">
              {picked.map(({ id, name }) => (
                <li key={id} className="flex min-h-11 items-center justify-between gap-3 text-sm">
                  <span className="min-w-0 wrap-anywhere">{name}</span>
                  <Button
                    size="icon"
                    variant="ghost"
                    className="shrink-0 pointer-coarse:size-11"
                    aria-label={`${m.cnt_staff_remove()} ${name}`}
                    onClick={() => onChange(picked.filter((one) => one.id !== id))}
                  >
                    <XIcon aria-hidden />
                  </Button>
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </ListState>
  );
}
