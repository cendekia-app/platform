import {
  createFoundation,
  createInstitution,
  updateFoundation,
  updateInstitution,
  type Foundation,
  type Institution,
} from "@cendekia/api-client/org";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useNavigate } from "@tanstack/react-router";

import { FormDialog, text } from "~/components/form-dialog";
import { matchOptions, ok, writeOptions } from "~/lib/console-api";

type NameFormProps = {
  title: string;
  description?: string;
  label: string;
  example: string;
  value?: string;
  send: (name: string, key: string) => Promise<unknown>;
  onClose: () => void;
};

function NameForm({ title, description, label, example, value, send, onClose }: NameFormProps) {
  return (
    <FormDialog
      title={title}
      description={description}
      onClose={onClose}
      send={(form, key) => send(text(form, "name") ?? "", key)}
    >
      {(errors) => (
        <Field label={label} error={errors.name}>
          <Input name="name" required maxLength={200} defaultValue={value} placeholder={example} />
        </Field>
      )}
    </FormDialog>
  );
}

/** Adds a foundation and opens its page, or corrects its name. */
export function FoundationForm({
  foundation,
  onClose,
}: {
  foundation?: Foundation;
  onClose: () => void;
}) {
  const navigate = useNavigate();
  return (
    <NameForm
      title={foundation ? m.console_foundation_edit() : m.console_foundation_new()}
      description={foundation ? undefined : m.console_foundation_new_hint()}
      label={m.console_foundation_name()}
      example={m.console_foundation_example()}
      value={foundation?.name}
      onClose={onClose}
      send={async (name, key) => {
        if (foundation)
          return updateFoundation(foundation.id, { name }, matchOptions(foundation.version));
        const { id } = await ok(createFoundation({ name }, writeOptions(key)));
        return navigate({ to: "/foundations/$foundationId", params: { foundationId: id } });
      }}
    />
  );
}

export function InstitutionForm({
  foundation,
  institution,
  onClose,
}: {
  foundation: string;
  institution?: Institution;
  onClose: () => void;
}) {
  return (
    <NameForm
      title={institution ? m.console_institution_edit() : m.console_institution_new()}
      description={institution ? undefined : m.console_institution_new_hint()}
      label={m.console_institution_name()}
      example={m.console_institution_example()}
      value={institution?.name}
      onClose={onClose}
      send={(name, key) =>
        institution
          ? updateInstitution(institution.id, { name }, matchOptions(institution.version))
          : createInstitution({ foundationId: foundation, name }, writeOptions(key))
      }
    />
  );
}
