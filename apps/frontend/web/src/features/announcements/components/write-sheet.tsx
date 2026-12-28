import type { Announcement, AnnouncementAudience } from "@cendekia/api-client/communication";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { announcementsApi, keys } from "../hooks/announcements-api";
import { audienceHints, audienceName, type Can } from "../model/announcement";

/** Writes a draft or changes one. A homeroom teacher starts at their own class. */
export function WriteSheet({
  unit,
  can,
  draft,
  onSaved,
  onClose,
}: {
  unit: string;
  can: Can;
  /** The draft to change; without one a new one is written. */
  draft?: Announcement;
  onSaved: (saved: Announcement) => void;
  onClose: () => void;
}) {
  const [audience, address] = useState<AnnouncementAudience>(
    draft?.audience ?? (can.everyone ? "school" : "class"),
  );
  const classes = useQuery({
    queryKey: keys.classes(unit),
    queryFn: () => announcementsApi.classes(unit),
    enabled: audience === "class",
  });
  return (
    <FormDialog
      wide
      title={draft ? m.ann_edit() : m.ann_write()}
      submit={m.ann_save_draft()}
      send={(key, form) => {
        const body = {
          title: formText(form, "title"),
          body: formText(form, "body"),
          audience,
          ...(audience === "class" ? { classGroupId: formText(form, "classGroupId") } : {}),
        };
        return draft
          ? announcementsApi.change(unit, draft, body)
          : announcementsApi.write(unit, key, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {can.everyone && (
            <Field label={m.ann_for()}>
              <ChoiceGroup
                value={audience}
                onValueChange={(value) => {
                  changed();
                  address(value as AnnouncementAudience);
                }}
              >
                {(["school", "staff", "class"] as const).map((key) => (
                  <ChoiceItem key={key} value={key}>
                    <span className="block font-medium">
                      {key === "class" ? m.ann_one_class() : audienceName({ audience: key })}
                    </span>
                    <span className="block text-muted-foreground">{audienceHints[key]()}</span>
                  </ChoiceItem>
                ))}
              </ChoiceGroup>
            </Field>
          )}
          {audience === "class" && (
            <ListState
              query={classes}
              explain={errorMessage}
              empty={
                classes.data?.length === 0 ? (
                  <p className="text-sm text-muted-foreground">{m.ann_no_class()}</p>
                ) : undefined
              }
            >
              {(rows) => (
                <Field label={m.ann_class()} error={errors.classGroupId}>
                  <Select
                    name="classGroupId"
                    required
                    placeholder={m.ann_class_pick()}
                    defaultValue={
                      draft?.classGroupId ?? (rows.length === 1 ? rows[0]?.id : undefined)
                    }
                    onValueChange={changed}
                    options={rows.map(({ id, name }) => ({ value: id, label: name }))}
                  />
                </Field>
              )}
            </ListState>
          )}
          <Field label={m.ann_title()} error={errors.title}>
            <Input
              name="title"
              required
              minLength={3}
              maxLength={120}
              placeholder={m.ann_title_example()}
              defaultValue={draft?.title}
            />
          </Field>
          <Field label={m.ann_body()} hint={m.ann_body_hint()} error={errors.body}>
            <Textarea
              name="body"
              required
              maxLength={4000}
              className="min-h-40"
              defaultValue={draft?.body}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
