import type {
  PayComponent,
  PayOpening,
  PaySetup,
  PaySetupForm,
  PayTerms,
} from "@cendekia/api-client/payroll";
import { m } from "@cendekia/i18n/messages";

/** What somebody types about one person. An amount of zero means that the component does not count for them. */
export type SetupDraft = {
  terms: PayTerms;
  amounts: Readonly<Record<string, number>>;
  opening?: PayOpening;
};

/** A new employee starts with the choices that hold for most. */
const usual: PayTerms = {
  taxStatus: "TK/0",
  permanent: true,
  health: true,
  accident: true,
  oldAge: true,
  pension: true,
};

export const draftOf = ({ setup }: PaySetup): SetupDraft => ({
  terms: setup?.terms ?? usual,
  amounts: Object.fromEntries(
    (setup?.amounts ?? []).map(({ componentId, amount }) => [componentId, amount]),
  ),
  ...(setup?.opening ? { opening: setup.opening } : {}),
});

export const formOf = ({ terms, amounts, opening }: SetupDraft): PaySetupForm => ({
  terms,
  amounts: Object.entries(amounts)
    .filter(([, amount]) => amount > 0)
    .map(([componentId, amount]) => ({ componentId, amount })),
  ...(opening ? { opening } : {}),
});

const sorted = (draft: SetupDraft) => {
  const form = formOf(draft);
  return JSON.stringify({
    ...form,
    amounts: form.amounts.toSorted((a, b) => a.componentId.localeCompare(b.componentId)),
  });
};
export const changed = (one: PaySetup, draft: SetupDraft) => sorted(draftOf(one)) !== sorted(draft);

export const emptyOpening = (year: number): PayOpening => ({
  year,
  months: 1,
  gross: 0,
  pension: 0,
  zakat: 0,
  tax: 0,
});

/** What somebody earns every month before lessons and deductions. */
export function monthly({ setup }: PaySetup, components: readonly PayComponent[]) {
  const kind = new Map(components.map((one) => [one.id, one.kind]));
  return (setup?.amounts ?? [])
    .filter(({ componentId }) => ["fixed", "variable"].includes(kind.get(componentId) ?? ""))
    .reduce((sum, { amount }) => sum + amount, 0);
}

/** "JKN, JKK dan JKM": the programmes somebody takes part in. */
export const programmes = (terms: PayTerms) =>
  (
    [
      ["health", m.pay_jkn],
      ["accident", m.pay_jkk_jkm],
      ["oldAge", m.pay_jht],
      ["pension", m.pay_jp],
    ] as const
  )
    .filter(([key]) => terms[key])
    .map(([, name]) => name())
    .join(", ") || m.pay_none();
