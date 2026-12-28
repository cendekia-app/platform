import type { StallSale } from "@cendekia/api-client/canteen";

import { errorMessage, isClientError, problemCode } from "~/api/errors";

import { formOf, type WaitingSale } from "../model/waiting-sale";
import { canteenApi } from "./canteen-api";

export type Outcome =
  | { is: "recorded"; sale: StallSale }
  | { is: "refused"; why: string; code: string | undefined }
  /** No answer: it may be recorded or not, so the same purchase is sent again under the same key. */
  | { is: "unknown" };

/** A queue waits at the till, so a connection that hangs counts as gone. */
const longestWait = 10_000;
/** Refusals that say nothing about the purchase: a sign-in that ran out, a slow or busy server. */
const passing = new Set([401, 408, 429]);

export async function sendSale(
  unit: string,
  stall: string,
  sale: WaitingSale,
  late: boolean,
): Promise<Outcome> {
  try {
    const signal = AbortSignal.timeout(longestWait);
    const form = formOf(sale, late);
    return { is: "recorded", sale: await canteenApi.sell(unit, stall, sale.key, form, signal) };
  } catch (error) {
    if (!isClientError(error) || passing.has(error.status)) return { is: "unknown" };
    return { is: "refused", why: errorMessage(error), code: problemCode(error) };
  }
}
