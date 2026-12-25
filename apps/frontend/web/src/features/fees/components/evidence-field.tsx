import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

/** The number of the signed file behind a proposal, as the school writes it. */
export function EvidenceField({ error }: { error: string | undefined }) {
  return (
    <Field label={m.fee_evidence()} hint={m.fee_evidence_hint()} error={error}>
      <Input
        name="evidence"
        required
        maxLength={64}
        pattern=".*[A-Za-z0-9].*"
        placeholder="012/SK/2026"
      />
    </Field>
  );
}
