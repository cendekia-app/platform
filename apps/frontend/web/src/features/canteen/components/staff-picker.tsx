import type { PocketStaff } from "@cendekia/api-client/canteen";
import { useQuery } from "@tanstack/react-query";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { NamesField } from "~/components/forms/names-field";

import { canteenApi, keys } from "../hooks/canteen-api";

/** Names several members of staff. */
export function StaffPicker({
  unit,
  ...field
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
      {({ items }) => <NamesField people={items} {...field} />}
    </ListState>
  );
}
