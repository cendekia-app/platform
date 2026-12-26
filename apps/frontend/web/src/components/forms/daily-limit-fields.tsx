import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";

import { FormError } from "~/api/errors";

/** No limit, an amount for a day, or nothing at all (0070 FR-003). */
export type DailyLimit = { kind: "none" | "amount" | "stop"; amount: number };

export const limitFrom = (limit: number | undefined): DailyLimit => ({
  kind: limit === undefined ? "none" : limit === 0 ? "stop" : "amount",
  amount: limit ?? 0,
});

/** What the API takes: absent for no limit, 0 to stop it. */
export function limitOf({ kind, amount }: DailyLimit): { dailyLimit?: number } {
  if (kind === "none") return {};
  if (kind === "stop") return { dailyLimit: 0 };
  if (amount <= 0) throw new FormError(m.pkt_limit_amount_missing());
  return { dailyLimit: amount };
}

export function DailyLimitFields({
  value,
  none = m.pkt_limit_none(),
  hint,
  onChange,
}: {
  value: DailyLimit;
  /** What it means when nobody sets a limit here. */
  none?: string;
  hint?: string;
  onChange: (value: DailyLimit) => void;
}) {
  return (
    <>
      <Field label={m.pkt_limit()} hint={hint}>
        <ChoiceGroup
          value={value.kind}
          onValueChange={(kind) => onChange({ ...value, kind: kind as DailyLimit["kind"] })}
        >
          <ChoiceItem value="none">{none}</ChoiceItem>
          <ChoiceItem value="amount">{m.pkt_limit_per_day()}</ChoiceItem>
          <ChoiceItem value="stop">{m.pkt_limit_stop()}</ChoiceItem>
        </ChoiceGroup>
      </Field>
      {value.kind === "amount" && (
        <Field label={m.pkt_limit_amount()}>
          <RupiahInput
            value={value.amount}
            onValueChange={(amount) => onChange({ ...value, amount })}
          />
        </Field>
      )}
    </>
  );
}
