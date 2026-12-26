import { listStudents, type StudentSummaryPage } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { ImagePicker } from "@cendekia/ui/components/image-picker";
import { Input } from "@cendekia/ui/components/input";
import { XIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { json, ok } from "~/api/desk-requests";
import { FormError } from "~/api/errors";
import { type Found, PersonPicker } from "~/components/directory/person-picker";
import { Check } from "~/components/forms/check";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { siteApi } from "../hooks/site-api";

const find = async (unit: string, q: string): Promise<Found[]> => {
  const { items } = await ok<StudentSummaryPage>(
    listStudents({ q, status: "active", limit: 8 }, json(unit)),
  );
  return items.map(({ id, fullName, nis }) => ({ id, name: fullName, note: nis }));
};

/** Adds a photo and says who can be recognised on it, or that nobody can. */
export function PhotoDialog({
  unit,
  onSaved,
  onClose,
}: {
  unit: string;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [photo, setPhoto] = useState<File>();
  const [children, name] = useState<Found[]>([]);
  const [nobody, sayNobody] = useState(false);
  return (
    <FormDialog
      title={m.web_photo_add()}
      submit={m.web_photo_save()}
      send={async (_, form) => {
        if (!photo) throw new FormError(m.web_photo_first());
        if (children.length === 0 && !nobody) throw new FormError(m.web_photo_say());
        await siteApi.addPhoto(
          unit,
          photo,
          formText(form, "caption"),
          children.map(({ id }) => id),
        );
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <ImagePicker
            value={photo}
            alt={m.web_photo()}
            action={photo ? m.web_photo_other() : m.web_photo_pick()}
            hint={m.web_photo_hint()}
            onPick={(file) => {
              setPhoto(file);
              changed();
            }}
          />
          <Field label={m.web_photo_caption()} error={errors.caption}>
            <Input
              name="caption"
              required
              maxLength={200}
              placeholder={m.web_photo_caption_example()}
            />
          </Field>
          {!nobody && (
            <div className="flex flex-col gap-2">
              <PersonPicker
                // A new field after each name, so that it is empty again.
                key={children.length}
                source={["school-site", unit]}
                find={async (term) =>
                  (await find(unit, term)).filter(({ id }) => !children.some((c) => c.id === id))
                }
                label={m.web_photo_who()}
                placeholder={m.web_photo_find()}
                required={false}
                onPick={(child) => {
                  if (child) name([...children, child]);
                  changed();
                }}
              />
              {children.length > 0 && (
                <ul className="divide-y rounded-lg px-3 ring-hairline">
                  {children.map((child) => (
                    <li
                      key={child.id}
                      className="flex min-h-11 items-center justify-between gap-3 text-sm"
                    >
                      <span className="min-w-0 wrap-anywhere">{child.name}</span>
                      <Button
                        size="icon"
                        variant="ghost"
                        className="shrink-0 pointer-coarse:size-11"
                        aria-label={m.web_photo_forget({ name: child.name })}
                        onClick={() => name(children.filter(({ id }) => id !== child.id))}
                      >
                        <XIcon aria-hidden />
                      </Button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )}
          {children.length === 0 && (
            <Check
              label={m.web_photo_nobody()}
              checked={nobody}
              onChange={(checked) => {
                sayNobody(checked);
                changed();
              }}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}
