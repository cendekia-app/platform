import {
  cancelMySignup,
  getMySignup,
  listPublishedPlans,
  sendSignup,
  type PublishedPlans,
  type Signup,
  type SignupRequest,
} from "@cendekia/api-client/billing";

import { ok } from "~/api/desk-requests";
import { refusalOf } from "~/api/errors";

const fresh = { cache: "no-store" as const };

export const signUpApi = {
  plans: () => ok<PublishedPlans>(listPublishedPlans(fresh)),
  /** The caller's newest request, null when they never sent one. */
  mine: () =>
    ok<Signup>(getMySignup(fresh)).catch((error: unknown) => {
      if (refusalOf(error) === "not-found") return null;
      throw error;
    }),
  send: (request: SignupRequest) => ok<Signup>(sendSignup(request, fresh)),
  cancel: () => ok<Signup>(cancelMySignup(fresh)),
};
