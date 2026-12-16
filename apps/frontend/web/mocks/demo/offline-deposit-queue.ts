import { z } from "zod";

import { type DepositForm, depositFormSchema } from "~/features/savings/model/deposit";
import type {
  OfflineDepositClaim,
  OfflineDepositIntent,
  OfflineDepositReceipt,
} from "~/features/savings/model/savings-repository";

import type { DemoDispatchRuntime } from "./offline-dispatch-runtime";

const scopeSchema = z.strictObject({
  scenario: z.string().min(1),
  actor: z.string().min(1),
  unit: z.string().min(1),
});

const entryFields = {
  scope: scopeSchema,
  key: z.uuid(),
  form: z.strictObject({ lines: depositFormSchema.shape.lines }),
  savedAt: z.int().nonnegative(),
  draftId: z.uuid().optional(),
};
const entrySchema = z.discriminatedUnion("phase", [
  z.strictObject({ ...entryFields, phase: z.literal("queued") }),
  // Markers missing a receipt or document owner remain blocked from deliberate retirement.
  z.strictObject({
    ...entryFields,
    phase: z.literal("dispatching"),
    claimId: z.uuid().optional(),
    ownerRun: z.uuid().optional(),
  }),
]);

// Bound the prototype to a short-lived tab intent, not a persisted ledger or mutation cache.
const maxAgeMs = 60 * 60 * 1000;

type DemoScope = z.infer<typeof scopeSchema>;
type Entry = z.infer<typeof entrySchema>;
type StoragePort = Pick<Storage, "getItem" | "setItem" | "removeItem">;

function belongsTo(entry: Entry, scope: DemoScope) {
  return (
    entry.scope.scenario === scope.scenario &&
    entry.scope.actor === scope.actor &&
    entry.scope.unit === scope.unit
  );
}

function onlyKnownAccounts(form: DepositForm, accounts: ReadonlySet<string>) {
  const ids = form.lines.map(({ accountId }) => accountId);
  return new Set(ids).size === ids.length && ids.every((id) => accounts.has(id));
}

function intentOf(entry: Entry): OfflineDepositIntent {
  return { key: entry.key, form: entry.form };
}

type ReadResult = { state: "empty" | "blocked" | "unavailable" } | { state: "entry"; entry: Entry };

function matchingRemoval(
  readScoped: () => ReadResult,
  permitsRemoval: (entry: Entry) => boolean,
  remove: () => void,
) {
  const result = readScoped();
  if (result.state !== "entry" || !permitsRemoval(result.entry)) return null;
  const marker = JSON.stringify(result.entry);
  // The displayed action belongs to this exact slot. Recheck before removing, including for old queued records.
  return () => {
    const current = readScoped();
    if (
      current.state !== "entry" ||
      !permitsRemoval(current.entry) ||
      JSON.stringify(current.entry) !== marker
    )
      return null;
    try {
      remove();
      return current.entry;
    } catch {
      return null;
    }
  };
}

function cleanupActions(
  read: () => ReadResult,
  remove: () => void,
  expires: (entry: Entry) => boolean,
  runtime?: DemoDispatchRuntime,
) {
  const isOrphaned = (entry: Entry) =>
    entry.phase === "dispatching" &&
    !!entry.claimId &&
    !!entry.ownerRun &&
    !!runtime &&
    entry.ownerRun !== runtime.id &&
    runtime.mayRetire();
  const expiredDraft = () => {
    const clear = matchingRemoval(read, expires, remove);
    return (
      clear &&
      (() => {
        const entry = clear();
        return entry ? intentOf(entry) : null;
      })
    );
  };
  const retireOrphaned = () => {
    const clear = matchingRemoval(read, isOrphaned, remove);
    return clear && (() => clear() !== null);
  };
  return { expiredDraft, retireOrphaned, isOrphaned };
}

function settlementActions(readScoped: () => ReadResult, remove: () => void) {
  const hasClaim = ({ key, claimId }: OfflineDepositReceipt) => {
    const result = readScoped();
    return (
      result.state === "entry" &&
      result.entry.phase === "dispatching" &&
      key === result.entry.key &&
      !!result.entry.claimId &&
      claimId === result.entry.claimId
    );
  };

  const settle = (receipt: OfflineDepositReceipt): boolean => {
    // Freshness/accounts gate sending, not cleanup of a specific acknowledged claim in this scope.
    if (!hasClaim(receipt)) return false;
    try {
      remove();
      return true;
    } catch {
      return false;
    }
  };

  return { hasClaim, settle };
}

/**
 * Local demo prototype for a single active synthetic identity/unit and one tab's storage.
 * "Queued" means known not dispatched. Claim durably marks it dispatching before returning the payload;
 * after a reload an unknown dispatch never automatically replays against the demo's reset ledger.
 * The caller must choose the active demo scope and connect any UI; this does not watch connectivity or send.
 */
export function createDemoOfflineDepositQueue({
  storage,
  scope,
  accounts,
  now,
  runtime,
}: {
  storage: StoragePort;
  scope: DemoScope;
  accounts: ReadonlySet<string>;
  now: () => number;
  runtime?: DemoDispatchRuntime;
}) {
  const validScope = scopeSchema.safeParse(scope);
  const entryKey = JSON.stringify([
    "cendekia:demo-queued-deposit:v1",
    scope.scenario,
    scope.actor,
    scope.unit,
  ]);

  const readScoped = (): ReadResult => {
    if (!validScope.success) return { state: "blocked" };
    let raw: string | null;
    try {
      raw = storage.getItem(entryKey);
    } catch {
      return { state: "unavailable" };
    }
    if (raw === null) return { state: "empty" };
    try {
      const parsed = entrySchema.safeParse(JSON.parse(raw));
      return parsed.success && belongsTo(parsed.data, validScope.data)
        ? { state: "entry", entry: parsed.data }
        : { state: "blocked" };
    } catch {
      return { state: "blocked" };
    }
  };

  const queue = (key: string, form: DepositForm): boolean => {
    if (!validScope.success) return false;
    try {
      if (storage.getItem(entryKey) !== null) return false;
      const parsed = entrySchema.safeParse({
        scope: validScope.data,
        key,
        form,
        phase: "queued",
        savedAt: now(),
        draftId: crypto.randomUUID(),
      });
      if (!parsed.success || !onlyKnownAccounts(parsed.data.form, accounts)) return false;
      storage.setItem(entryKey, JSON.stringify(parsed.data));
      return true;
    } catch {
      return false;
    }
  };

  const eligible = (entry: Entry) => {
    const age = now() - entry.savedAt;
    return (
      Number.isFinite(age) && age >= 0 && age <= maxAgeMs && onlyKnownAccounts(entry.form, accounts)
    );
  };

  const isExpiredDraft = (entry: Entry) => {
    const age = now() - entry.savedAt;
    return (
      entry.phase === "queued" &&
      Number.isFinite(age) &&
      age > maxAgeMs &&
      onlyKnownAccounts(entry.form, accounts)
    );
  };

  const { expiredDraft, retireOrphaned, isOrphaned } = cleanupActions(
    readScoped,
    () => storage.removeItem(entryKey),
    isExpiredDraft,
    runtime,
  );

  const inspect = () => {
    const result = readScoped();
    if (result.state !== "entry") return result.state;
    if (result.entry.phase === "dispatching")
      return isOrphaned(result.entry) ? "orphaned" : "dispatching";
    if (isExpiredDraft(result.entry)) return "expired";
    return eligible(result.entry) ? "queued" : "blocked";
  };

  const readEligibleQueued = (): Entry | null => {
    const result = readScoped();
    if (result.state !== "entry") return null;
    return result.entry.phase === "queued" && eligible(result.entry) ? result.entry : null;
  };

  const queued = (): OfflineDepositIntent | null => {
    const entry = readEligibleQueued();
    return entry ? intentOf(entry) : null;
  };

  const claim = (): OfflineDepositClaim | null => {
    const entry = readEligibleQueued();
    if (!entry) return null;
    try {
      const claimId = crypto.randomUUID();
      storage.setItem(
        entryKey,
        JSON.stringify({ ...entry, phase: "dispatching", claimId, ownerRun: runtime?.id }),
      );
      return { ...intentOf(entry), claimId };
    } catch {
      return null;
    }
  };

  const { hasClaim, settle } = settlementActions(readScoped, () => storage.removeItem(entryKey));

  return { inspect, queue, queued, expiredDraft, retireOrphaned, claim, hasClaim, settle };
}
