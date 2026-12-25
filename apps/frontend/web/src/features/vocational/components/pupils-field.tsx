import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { FormError, isClientError } from "~/api/errors";
import { ClassPupils } from "~/components/directory/class-pupils";

import { type Picked, pickMore, refusedPupil } from "../model/picked";

/** Sends a list of pupils; a refusal of one of them says who it is. */
export async function sendPupils<T>(picked: Picked, send: (ids: string[]) => Promise<T>) {
  if (picked.ids.length === 0) throw new FormError(m.aff_choose_some());
  try {
    return await send([...picked.ids]);
  } catch (error) {
    const refusal = isClientError(error) && refusedPupil(error, picked);
    throw refusal ? new FormError(refusal, { cause: error }) : error;
  }
}

export function PupilsField({
  unit,
  today,
  picked,
  onPick,
}: {
  unit: string;
  today: string;
  picked: Picked;
  onPick: (picked: Picked) => void;
}) {
  return (
    <>
      <ClassPupils
        unit={unit}
        today={today}
        value={picked.ids}
        onChange={(ids, shown) => onPick(pickMore(picked, ids, shown))}
      />
      <output className="text-sm font-medium tabular">
        {m.hlq_picked({ count: formatNumber(picked.ids.length) })}
      </output>
    </>
  );
}
