import { m } from "@cendekia/i18n/messages";

const problems: Record<string, () => string> = {
  "completeness-below-threshold": m.activation_below,
  "savings-not-cleared": m.activation_blocked,
  "deployment-not-cleared": m.activation_deployment,
  "idempotency-key-reused": m.activation_key_reused,
  "activation-exists": m.activation_exists,
  "first-unit-not-proven": m.activation_week,
  "upload-not-found": m.activation_upload,
  "upload-too-large": m.activation_pdf_hint,
  "upload-type-not-allowed": m.activation_pdf_hint,
};

export function activationRefusal(code: string, status: number) {
  return problems[code]?.() ?? (status === 422 ? m.activation_invalid() : m.activation_failed());
}
