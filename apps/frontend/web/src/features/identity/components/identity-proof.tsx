import { ApiError } from "@cendekia/api-client";
import { useAuth, useReverification } from "@clerk/react";
import { isReverificationCancelledError } from "@clerk/react/errors";
import { type ReactNode, useCallback } from "react";

import { ProofCancelled, ProofProvider, type WithProof } from "~/providers/identity-proof";

/** What Clerk reads as "ask this person again": the second factor if the account has one, within ten minutes. */
const askAgain = {
  clerk_error: {
    type: "forbidden",
    reason: "reverification-error",
    metadata: { reverification: { level: "second_factor", afterMinutes: 10 } },
  },
} as const;

const needsProof = (error: unknown) =>
  error instanceof ApiError && error.type?.endsWith("/problems/step-up-required");

/** Lets a page run a guarded action: Clerk asks for the proof, then the action runs again with the new session. */
export function IdentityProof({ children }: { children: ReactNode }) {
  const { getToken } = useAuth();
  const ask = useReverification((action: () => Promise<unknown>) => action());
  const run: WithProof = useCallback(
    async <T,>(action: () => Promise<T>) => {
      let asked = false;
      const attempt = async () => {
        // The session token kept from before the question still carries the old proof.
        if (asked) await getToken({ skipCache: true });
        try {
          return await action();
        } catch (error) {
          if (asked || !needsProof(error)) throw error;
          asked = true;
          return askAgain;
        }
      };
      try {
        return (await ask(attempt)) as T;
      } catch (error) {
        if (isReverificationCancelledError(error)) throw new ProofCancelled();
        throw error;
      }
    },
    [ask, getToken],
  );
  return <ProofProvider value={run}>{children}</ProofProvider>;
}
