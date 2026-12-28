import type { LessonMaterial } from "@cendekia/api-client/learning";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { PlusIcon, TrashIcon } from "@phosphor-icons/react";

const most = 20;

/** What pupils read in the lesson: a text to print, a link, or both. */
export function MaterialFields({
  materials,
  onChange,
}: {
  materials: readonly LessonMaterial[];
  onChange: (materials: LessonMaterial[]) => void;
}) {
  const change = (index: number, next: Partial<LessonMaterial>) =>
    onChange(materials.map((one, i) => (i === index ? { ...one, ...next } : one)));
  return (
    <fieldset className="flex min-w-0 flex-col gap-3">
      <legend className="mb-1.5 text-sm font-medium">{m.lrn_materials()}</legend>
      {materials.map(({ title, text, link }, index) => {
        const number = formatNumber(index + 1);
        return (
          <div key={number} className="flex flex-col gap-3 border-t pt-3">
            <div className="flex items-end gap-2">
              <div className="min-w-0 flex-1">
                <Field label={m.lrn_material_name({ number })}>
                  <Input
                    required
                    maxLength={150}
                    value={title}
                    onChange={(event) => change(index, { title: event.target.value })}
                  />
                </Field>
              </div>
              <Button
                size="icon"
                variant="ghost"
                aria-label={m.lrn_material_remove({ number })}
                onClick={() => onChange(materials.filter((_, i) => i !== index))}
              >
                <TrashIcon />
              </Button>
            </div>
            <Field label={m.lrn_material_text({ number })}>
              <Textarea
                maxLength={10_000}
                value={text}
                onChange={(event) => change(index, { text: event.target.value })}
              />
            </Field>
            <Field label={m.lrn_material_link({ number })}>
              <Input
                type="url"
                maxLength={500}
                placeholder="https://"
                value={link}
                onChange={(event) => change(index, { link: event.target.value.trim() })}
              />
            </Field>
          </div>
        );
      })}
      {materials.length < most && (
        <Button
          className="self-start"
          onClick={() => onChange([...materials, { title: "", text: "", link: "" }])}
        >
          <PlusIcon aria-hidden />
          {m.lrn_material_add()}
        </Button>
      )}
    </fieldset>
  );
}
