import type { MembershipRefusal } from "../model/refusal";

/** A refusal said in place, next to the action that caused it, so a toast is never the only place it appears. */
export function RefusalNotice({ refusal }: { refusal: MembershipRefusal }) {
  return (
    <div
      role="alert"
      className="rounded-lg bg-destructive-soft px-3 py-2.5 text-sm text-destructive-ink"
    >
      <p className="font-medium">{refusal.title}</p>
      {refusal.hint && <p className="mt-0.5">{refusal.hint}</p>}
    </div>
  );
}
