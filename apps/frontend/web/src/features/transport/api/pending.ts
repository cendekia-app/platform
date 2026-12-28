import { lockText, unlockText } from "~/lib/locked-text";

import { pendingMark, type PendingMark } from "../model/manifest";

const lock = "unsent-shuttle";
export const placeOf = (account: string, unit: string, id: string) =>
  "rides:v1:" + JSON.stringify([account, unit, id]) + ":";

export async function loadMarks(prefix: string) {
  const list = await Promise.all(
    Object.keys(localStorage)
      .filter((k) => k.startsWith(prefix))
      .map(async (place) => {
        const row = pendingMark.parse(
          JSON.parse(await unlockText(lock, place, localStorage.getItem(place) ?? "")),
        );
        if (prefix + row.key !== place) throw new Error("unknown mark");
        return row;
      }),
  );
  return list.toSorted((a, b) => a.version - b.version);
}

export async function keepMark(prefix: string, row: PendingMark) {
  const place = prefix + row.key;
  localStorage.setItem(place, await lockText(lock, place, JSON.stringify(row)));
}

export function forgetMark(prefix: string, row: PendingMark) {
  localStorage.removeItem(prefix + row.key);
}
