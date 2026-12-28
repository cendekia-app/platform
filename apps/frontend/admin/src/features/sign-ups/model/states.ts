import type { Signup } from "@cendekia/api-client/billing";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

export type SignUpState = Signup["state"];

export const signUpStates: Record<SignUpState, { label: () => string; tone: BadgeTone }> = {
  submitted: { label: m.console_signup_submitted, tone: "warning" },
  accepted: { label: m.console_signup_accepted, tone: "success" },
  declined: { label: m.console_signup_declined, tone: "neutral" },
  cancelled: { label: m.console_signup_cancelled, tone: "neutral" },
};
