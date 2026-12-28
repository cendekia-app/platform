import type { CoopProduct, CoopProductForm } from "@cendekia/api-client/coop";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { AskDialog } from "~/components/forms/ask-dialog";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { coopApi } from "../hooks/coop-api";
import { type SizeLine, newSize, sizesFrom, variantsOf } from "../model/sizes";

/** Adds a product or changes one: its name, its sizes and their prices (0071 FR-010). */
export function ProductDialog({
  unit,
  product,
  schoolGoods,
  onSaved,
  onClose,
}: {
  unit: string;
  product?: CoopProduct;
  /** Uniforms and textbooks are open for this school (0071 BR-008). */
  schoolGoods: boolean;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [kind, setKind] = useState<CoopProductForm["kind"]>(product?.kind ?? "general");
  const [sizes, setSizes] = useState(() => sizesFrom(product?.variants ?? []));
  const [removing, remove] = useState(false);
  return (
    <FormDialog<unknown>
      title={product ? m.cps_product_change() : m.cps_product_new()}
      submit={m.cps_product_save()}
      send={async (_, form) => {
        const saved = {
          name: formText(form, "name"),
          about: formText(form, "about"),
          kind,
          variants: variantsOf(sizes),
        };
        return product
          ? coopApi.saveProduct(unit, product, { ...saved, archived: false })
          : coopApi.addProduct(unit, saved);
      }}
      onSaved={() => onSaved(m.cps_product_saved())}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.cnt_item_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={80}
              pattern=".*\S.*"
              title={m.form_required()}
              placeholder={m.cps_product_example()}
              defaultValue={product?.name}
            />
          </Field>
          {(schoolGoods || kind !== "general") && (
            <Field label={m.cps_kind()}>
              <ChoiceGroup
                value={kind}
                onValueChange={(next) => {
                  setKind(next as CoopProductForm["kind"]);
                  changed();
                }}
              >
                <ChoiceItem value="general">{m.cop_general()}</ChoiceItem>
                <ChoiceItem value="uniform">{m.cop_uniform()}</ChoiceItem>
                <ChoiceItem value="textbook">{m.cop_textbook()}</ChoiceItem>
              </ChoiceGroup>
            </Field>
          )}
          <Sizes
            sizes={sizes}
            onChange={(next) => {
              setSizes(next);
              changed();
            }}
          />
          <Field label={m.cps_about()} optional hint={m.cps_about_hint()}>
            <Textarea
              name="about"
              rows={2}
              maxLength={500}
              defaultValue={product?.about}
              placeholder={m.cps_about_example()}
            />
          </Field>
          {product && (
            <Button
              variant="ghost"
              className="self-start pointer-coarse:min-h-11"
              onClick={() => remove(true)}
            >
              {m.cps_product_remove()}
            </Button>
          )}
          {product && removing && (
            <AskDialog
              title={m.cps_product_remove_ask({ name: product.name })}
              about={m.cps_product_remove_about()}
              action={m.cps_product_remove()}
              send={() =>
                coopApi.saveProduct(unit, product, {
                  name: product.name,
                  kind: product.kind,
                  about: product.about,
                  variants: product.variants.map(({ id, label, price }) => ({ id, label, price })),
                  archived: true,
                })
              }
              onDone={() => onSaved(m.cps_product_removed())}
              onClose={() => remove(false)}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}

function Sizes({
  sizes,
  onChange,
}: {
  sizes: readonly SizeLine[];
  onChange: (sizes: SizeLine[]) => void;
}) {
  const set = (line: SizeLine) => onChange(sizes.map((one) => (one.key === line.key ? line : one)));
  return (
    <fieldset className="flex min-w-0 flex-col gap-2">
      <legend className="mb-1.5 text-sm font-medium">{m.cps_sizes()}</legend>
      {sizes.map((line, index) => (
        <div key={line.key} className="grid grid-cols-[minmax(0,1fr)_9rem_auto] gap-2">
          <Input
            aria-label={m.cps_size_name({ count: String(index + 1) })}
            placeholder={m.cps_size_example()}
            maxLength={30}
            value={line.label}
            onChange={(event) => set({ ...line, label: event.target.value })}
          />
          <RupiahInput
            aria-label={m.cnt_item_price({ name: line.label || m.cps_size_one() })}
            value={line.price}
            onValueChange={(price) => set({ ...line, price: Math.min(price, 100_000_000) })}
          />
          <Button
            size="icon"
            variant="ghost"
            className="pointer-coarse:size-11"
            disabled={sizes.length === 1}
            aria-label={m.cnt_item_remove({ name: line.label || m.cps_size_one() })}
            onClick={() => onChange(sizes.filter(({ key }) => key !== line.key))}
          >
            <TrashIcon aria-hidden />
          </Button>
        </div>
      ))}
      <p className="text-sm text-muted-foreground">{m.cps_sizes_hint()}</p>
      <Button
        className="self-start pointer-coarse:min-h-11"
        disabled={sizes.length >= 30}
        onClick={() => onChange([...sizes, newSize()])}
      >
        <PlusIcon aria-hidden />
        {m.cps_size_add()}
      </Button>
    </fieldset>
  );
}
