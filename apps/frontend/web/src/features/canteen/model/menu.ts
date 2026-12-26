import type { StallMenuForm, StallMenuItem } from "@cendekia/api-client/canteen";
import { m } from "@cendekia/i18n/messages";

import { FormError } from "~/api/errors";

/** A line of the menu while it is changed. `key` stays when the name does not. */
export type MenuLine = { key: string; id?: string; name: string; price: number; learning: boolean };

export const newLine = (): MenuLine => ({
  key: crypto.randomUUID(),
  name: "",
  price: 0,
  learning: false,
});
export const linesFrom = (menu: readonly StallMenuItem[]): MenuLine[] =>
  menu.length > 0 ? menu.map((item) => ({ key: item.id, ...item })) : [newLine()];

/** Lines without a name and a price were never filled in, so they fall out. */
export function menuOf(lines: readonly MenuLine[]): StallMenuForm {
  const names = new Set<string>();
  const items = lines
    .map(({ key: _, name, ...line }) => ({ ...line, name: name.trim() }))
    .filter(({ name, price }) => name || price > 0);
  for (const { name, price } of items) {
    if (!name) throw new FormError(m.cnt_menu_no_name());
    if (price <= 0) throw new FormError(m.cnt_menu_no_price({ name }));
    if (names.has(name)) throw new FormError(m.cnt_menu_twice({ name }));
    names.add(name);
  }
  return { items };
}
