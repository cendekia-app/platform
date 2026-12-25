import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import { Select } from "@cendekia/ui/components/select";

export type WordVia = "phone" | "in_person";

/** Which verified guardian gave their word to the school and how. Nobody else's word counts. */
export function GuardianWordFields({
  label,
  guardians,
  via,
  onVia,
  error,
  changed,
}: {
  label: string;
  guardians: readonly { id: string; name: string; verified: boolean }[];
  via: WordVia;
  /** Without it the way is known, and nobody is asked. */
  onVia?: ((via: WordVia) => void) | undefined;
  error: string | undefined;
  changed: () => void;
}) {
  const verified = guardians.filter((guardian) => guardian.verified);
  if (verified.length === 0) return <Notice tone="danger" title={m.lvo_nobody()} />;
  return (
    <>
      <Field label={label} error={error}>
        <Select
          name="guardianId"
          required
          placeholder={m.lvo_agreed_pick()}
          defaultValue={verified.length === 1 ? verified[0]?.id : undefined}
          onValueChange={changed}
          options={verified.map(({ id, name }) => ({ value: id, label: name }))}
        />
      </Field>
      {guardians
        .filter((guardian) => !guardian.verified)
        .map(({ id, name }) => (
          <p key={id} className="text-sm text-muted-foreground">
            {m.lvo_unverified({ name })}
          </p>
        ))}
      {onVia && (
        <Field label={m.lvo_via()}>
          <ChoiceGroup
            className="grid grid-cols-2"
            value={via}
            onValueChange={(next) => {
              onVia(next === "in_person" ? "in_person" : "phone");
              changed();
            }}
          >
            <ChoiceItem value="phone">{m.lvo_phone()}</ChoiceItem>
            <ChoiceItem value="in_person">{m.lvo_in_person()}</ChoiceItem>
          </ChoiceGroup>
        </Field>
      )}
    </>
  );
}
