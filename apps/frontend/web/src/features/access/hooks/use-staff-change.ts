import { m } from "@cendekia/i18n/messages";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRef } from "react";
import { toast } from "sonner";

import type { Repositories } from "~/api/repositories";
import { useRepositories } from "~/providers/repositories";

type Change = Parameters<Repositories["identity"]["change"]>[1];

const done: Record<Change["action"], () => string> = {
  invite: m.entry_invited,
  resend: m.entry_resent,
  revoke: m.entry_invite_cancelled,
  reset: m.entry_reset_done,
  disable: m.entry_disabled_done,
  enable: m.entry_enabled_done,
};

/** One change to a staff member's sign-in. Trying the same change again reuses its key, so it never runs twice. */
export function useStaffChange(unit: string, onDone: () => void) {
  const { identity } = useRepositories();
  const client = useQueryClient();
  const attempt = useRef({ change: "", key: "" });
  return useMutation({
    mutationFn: (change: Change) => {
      const same = JSON.stringify(change);
      if (attempt.current.change !== same)
        attempt.current = { change: same, key: crypto.randomUUID() };
      return identity.change(unit, change, attempt.current.key);
    },
    onSuccess: (_, change) => {
      toast.success(done[change.action]());
      onDone();
    },
    onSettled: () =>
      Promise.all([
        client.invalidateQueries({ queryKey: ["access", "staff", unit] }),
        client.invalidateQueries({ queryKey: ["access", "members", unit] }),
      ]),
  });
}
