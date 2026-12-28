import { acceptSignup, declineSignup, type Signup } from "@cendekia/api-client/billing";
import { createFoundation, createInstitution } from "@cendekia/api-client/org";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Textarea } from "@cendekia/ui/components/textarea";

import { FormDialog, text } from "~/components/form-dialog";
import { matchOptions, ok, writeOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";

type Props = { request: Signup; onClose: () => void };

const fresh = "new";

/** A new customer starts with one institution of the same name, which staff can rename or add to later. */
async function openFoundation(name: string, key: string) {
  const { id } = await ok(createFoundation({ name }, writeOptions(`${key}-foundation`)));
  await createInstitution({ foundationId: id, name }, writeOptions(`${key}-institution`));
  return id;
}

/** Accepts a request for a new foundation or for one that is already a customer. */
export function AcceptForm({ request, onClose }: Props) {
  const { foundations } = useDirectory();
  return (
    <FormDialog
      title={m.console_signup_accept_title()}
      description={m.console_signup_accept_about()}
      submit={m.console_signup_accept()}
      saved={m.console_signup_accept_done()}
      onClose={onClose}
      send={async (form, key) => {
        const picked = text(form, "foundationId") ?? fresh;
        const foundationId =
          picked === fresh ? await openFoundation(request.foundationName, key) : picked;
        return acceptSignup(request.id, { foundationId }, matchOptions(request.version));
      }}
    >
      {(errors) => (
        <Field
          label={m.console_foundation()}
          hint={m.console_signup_foundation_hint()}
          error={errors.foundationId}
        >
          <SearchSelect
            name="foundationId"
            required
            defaultValue={fresh}
            options={[
              {
                value: fresh,
                label: m.console_signup_foundation_new({ name: request.foundationName }),
              },
              ...foundations.map(({ id, name }) => ({ value: id, label: name })),
            ]}
          />
        </Field>
      )}
    </FormDialog>
  );
}

export function DeclineForm({ request, onClose }: Props) {
  return (
    <FormDialog
      title={m.console_signup_decline_title()}
      description={m.console_signup_decline_about()}
      submit={m.console_signup_decline()}
      saved={m.console_signup_decline_done()}
      onClose={onClose}
      send={(form) =>
        declineSignup(
          request.id,
          { reason: text(form, "reason") ?? "" },
          matchOptions(request.version),
        )
      }
    >
      {(errors) => (
        <Field label={m.console_signup_reason()} error={errors.reason}>
          <Textarea
            name="reason"
            required
            minLength={10}
            maxLength={500}
            rows={4}
            placeholder={m.console_signup_reason_example()}
          />
        </Field>
      )}
    </FormDialog>
  );
}
