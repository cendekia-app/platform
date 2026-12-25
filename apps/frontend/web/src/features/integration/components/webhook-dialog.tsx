import type { IssuedWebhook, NewWebhook } from "@cendekia/api-client/integration";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { integrationApi } from "../hooks/integration-api";
import { chosenEvents, events } from "../model/standing";
import { Choices } from "./choices";

/** Where the messages go, and which changes send one. */
export function WebhookDialog({
  unit,
  onSaved,
  onClose,
}: {
  unit: string;
  onSaved: (made: IssuedWebhook) => void;
  onClose: () => void;
}) {
  const [chosen, choose] = useState<NewWebhook["events"]>([...chosenEvents]);
  return (
    <FormDialog
      title={m.api_hook_add()}
      submit={m.api_hook_add()}
      send={async (key, form) => {
        if (!chosen.length) throw new FormError(m.api_events_missing());
        return integrationApi.addWebhook(unit, key, {
          address: formText(form, "address"),
          events: chosen,
        });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.api_address()} hint={m.api_address_hint()} error={errors.address}>
            <Input
              name="address"
              required
              maxLength={500}
              inputMode="url"
              autoCapitalize="none"
              spellCheck={false}
              pattern="\s*https://\S+\s*"
              title={m.api_address_invalid()}
              placeholder="https://perpustakaan.sekolah.sch.id/pesan"
            />
          </Field>
          <Choices
            label={m.api_events()}
            options={chosenEvents.map((value) => ({ value, label: events[value]() }))}
            value={chosen}
            onChange={(next) => {
              changed();
              choose(next);
            }}
          />
        </>
      )}
    </FormDialog>
  );
}
