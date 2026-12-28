import type { CoopVariant, CoopVariantForm } from "@cendekia/api-client/coop";
import { m } from "@cendekia/i18n/messages";

import { FormError } from "~/api/errors";

/** A size while it is changed. `key` stays when the name does not. */
export type SizeLine = { key: string; id?: string; label: string; price: number };

export const newSize = (): SizeLine => ({ key: crypto.randomUUID(), label: "", price: 0 });
export const sizesFrom = (variants: readonly CoopVariant[]): SizeLine[] =>
  variants.length > 0
    ? variants.map(({ id, label, price }) => ({ key: id, id, label, price }))
    : [newSize()];

/** Lines without a name and a price were never filled in, so they fall out. One size needs no name. */
export function variantsOf(lines: readonly SizeLine[]): CoopVariantForm[] {
  const used = lines.filter(({ label, price }) => label.trim() || price > 0);
  if (used.length === 0) throw new FormError(m.cps_size_no_price());
  return used.map(({ id, label, price }) => {
    if (price <= 0) throw new FormError(m.cps_size_no_price());
    if (!label.trim() && used.length > 1) throw new FormError(m.cps_size_no_name());
    const size = { label: label.trim(), price };
    return id ? Object.assign(size, { id }) : size;
  });
}
