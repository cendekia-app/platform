import type { SiteSettings } from "@cendekia/api-client/communication";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { siteApi } from "../hooks/site-api";

/** The address of the site and the line under the name of the school (0072 FR-001). */
export const AddressDialog = ({
  unit,
  settings,
  onSaved,
  onClose,
}: {
  unit: string;
  /** Absent before the first time. */
  settings?: SiteSettings;
  onSaved: () => void;
  onClose: () => void;
}) => (
  <FormDialog
    title={settings ? m.web_change() : m.web_make()}
    submit={settings ? m.web_change() : m.web_make()}
    send={(_, form) =>
      siteApi.save(unit, settings?.version ?? 0, {
        address: formText(form, "address").toLowerCase(),
        tagline: formText(form, "tagline"),
      })
    }
    onSaved={onSaved}
    onClose={onClose}
  >
    {(errors) => (
      <>
        <Field label={m.web_address()} hint={m.web_address_hint()} error={errors.address}>
          <Input
            name="address"
            required
            autoCapitalize="none"
            spellCheck={false}
            maxLength={40}
            pattern="[A-Za-z0-9][A-Za-z0-9\-]{1,38}[A-Za-z0-9]"
            title={m.web_address_invalid()}
            placeholder={m.web_address_example()}
            defaultValue={settings?.address}
          />
        </Field>
        <Field label={m.web_tagline()} error={errors.tagline}>
          <Input
            name="tagline"
            maxLength={200}
            placeholder={m.web_tagline_example()}
            defaultValue={settings?.tagline}
          />
        </Field>
      </>
    )}
  </FormDialog>
);
