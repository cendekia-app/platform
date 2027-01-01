import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";

/**
 * What to tell the teller about a refused deposit, in plain Indonesian. A card that is blocked, not the student's or
 * unknown all answer `card-blocked`, on purpose: the desk learns nothing about the card, and the balance is safe.
 * Null for anything else, which the shared error message covers.
 */
export function tellerProblemOf(error: unknown): string | null {
  if (!(error instanceof ApiError)) return null;
  switch (error.type?.split("/problems/")[1]) {
    case "card-blocked":
      return m.teller_card_blocked();
    case "account-closed":
      return m.teller_account_closed();
    case "student-not-registered":
    case "student-status-unavailable":
      return m.teller_not_registered();
    case "channel-not-enabled":
      return m.teller_channel_off();
    case "ledger-busy":
      return m.teller_busy();
    default:
      return error.status === 403 ? m.teller_forbidden() : null;
  }
}
