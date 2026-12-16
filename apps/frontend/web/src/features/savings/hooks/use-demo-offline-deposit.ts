import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { onlineManager } from "@tanstack/react-query";
import { useEffect, useLayoutEffect, useReducer, useRef, useState } from "react";
import { toast } from "sonner";

import type { DepositForm } from "../model/deposit";
import type { OfflineDepositIntents } from "../model/savings-repository";
import type { PendingDeposits } from "./use-pending-deposits";

type SendDeposit = (input: {
  form: DepositForm;
  key: string;
  unit: string;
}) => Promise<CollectiveDeposit>;

/** Only an opted-in local demo offers this capability. A missing port leaves normal form submission untouched. */
export function useDemoOfflineDeposit(
  offline: OfflineDepositIntents | null | undefined,
  unit: string | null,
  pending: PendingDeposits,
  sendDeposit: SendDeposit,
) {
  const [, refresh] = useReducer((value: number) => value + 1, 0);
  const [saveFailed, setSaveFailed] = useState(false);

  const active = useRef<OfflineDepositIntents | null>(null);
  useLayoutEffect(() => {
    active.current = offline ?? null;
    return () => {
      active.current = null;
    };
  }, [offline]);

  useEffect(() => {
    if (!offline || !unit) return undefined;
    const reconnect = (online: boolean) => {
      if (!online || active.current !== offline) return;

      const original = offline.claim();
      refresh();
      if (!original) return;
      const dispatch = async () => {
        try {
          const result = await sendDeposit({ form: original.form, key: original.key, unit });
          const cleared = offline.settle(original);
          toast.success(m.deposit_saved({ count: result.count }), {
            description: formatRupiah(result.total),
          });
          const { key, claimId } = original;
          pending.rememberConfirmation(
            unit,
            original.form.lines,
            cleared ? undefined : { key, claimId },
          );
        } catch {
          // It started dispatch. Do not automatically replay it, even after remounting.
        } finally {
          if (active.current === offline) refresh();
        }
      };
      void dispatch();
    };
    const unsubscribe = onlineManager.subscribe(reconnect);
    reconnect(onlineManager.isOnline());
    return unsubscribe;
  }, [offline, unit, pending, sendDeposit]);

  const handlesSubmit = (form: DepositForm, alreadyPending: boolean) => {
    if (!offline || !unit) return false;
    if (offline.inspect() !== "empty") return true;
    if (onlineManager.isOnline()) {
      if (saveFailed) setSaveFailed(false);
      return false;
    }
    const saved = !alreadyPending && offline.queue(crypto.randomUUID(), { lines: form.lines });
    setSaveFailed(!saved);
    if (saved) refresh();
    return true;
  };

  // Re-read after this form changes storage or a scope-matched confirmation rerenders it.
  const state = offline?.inspect();
  const receipt = pending.settled(unit)?.unclearedDemoReceipt;
  const confirmedAndBlocked = state === "dispatching" && receipt && offline?.hasClaim(receipt);
  const queued = state === "queued" ? (offline?.queued() ?? null) : null;
  const { discardExpired, discardFailed } = useDemoDraftDiscard(offline, state, refresh);
  const locked = locksDemoForm(state);
  return {
    queued,
    locked,
    disabled: locked || state === "unavailable",
    handlesSubmit,
    discardExpired,
    notice: confirmedAndBlocked
      ? m.deposit_demo_offline_confirmed_cleanup()
      : noticeOf(state, saveFailed, discardFailed),
  };
}

type OfflineState = ReturnType<OfflineDepositIntents["inspect"]> | undefined;

function locksDemoForm(state: OfflineState) {
  return (
    state === "queued" || state === "dispatching" || state === "blocked" || state === "expired"
  );
}

function useDemoDraftDiscard(
  offline: OfflineDepositIntents | null | undefined,
  state: OfflineState,
  refresh: () => void,
) {
  const [discardFailed, setDiscardFailed] = useState(false);
  const retire = state === "expired" ? offline?.expiredDraft() : null;
  const discardExpired = retire
    ? () => {
        const discarded = retire();
        setDiscardFailed(!discarded);
        refresh();
        return discarded;
      }
    : null;
  return { discardExpired, discardFailed };
}

function noticeOf(state: OfflineState, saveFailed: boolean, discardFailed: boolean) {
  if (state === "queued") return m.deposit_demo_offline_saved();
  if (state === "expired")
    return discardFailed
      ? m.deposit_demo_offline_discard_failed()
      : m.deposit_demo_offline_expired();
  if (state === "dispatching" || state === "blocked") return m.deposit_demo_offline_blocked();
  if (state === "unavailable") return m.deposit_demo_offline_unavailable();
  return saveFailed ? m.deposit_demo_offline_not_saved() : "";
}
