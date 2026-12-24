import { createOnboardingGrant, getUnitOnboarding } from "@cendekia/api-client/access";
import { createInvitation, listInvitations } from "@cendekia/api-client/auth";
import { createStaff, listStaff, type CreateStaffRequestGender } from "@cendekia/api-client/people";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { everyPage, ok, readOptions, writeOptions } from "~/lib/console-api";

/** How long Cendekia may work in a school that has no staff yet (0005 FR-022 allows at most 14 days). */
const days = 14;

type Person = { fullName: string; gender: CreateStaffRequestGender; email: string };
export type FirstOperator =
  | { state: "none" }
  | { state: "invited"; email: string }
  | { state: "joined" };

/** Acts in one school: these three modules know it by the header, not by the address. */
const inUnit = <T extends object>(
  unit: string,
  options: T,
  headers: Record<string, string> = {},
) => ({
  ...options,
  headers: { ...headers, "X-Unit-ID": unit },
});

/** How far the first operator of a school is; the invitation can be read only while the preparation is open. */
export async function readFirstOperator(unit: string): Promise<FirstOperator> {
  const { state } = await ok(getUnitOnboarding(unit, readOptions));
  if (state === "staffed") return { state: "joined" };
  if (state === "none") return { state: "none" };
  const { items } = await ok(listInvitations({ limit: 50 }, inUnit(unit, readOptions)));
  const waiting = items.find((item) => item.status === "pending");
  return waiting ? { state: "invited", email: waiting.maskedEmail } : { state: "none" };
}

/**
 * Opens onboarding access, records the person and invites them. Each part that an earlier, broken attempt already made is
 * used again, so sending twice never leaves two records.
 */
export async function inviteFirstOperator(unit: string, person: Person, key: string) {
  const { state } = await ok(getUnitOnboarding(unit, readOptions));
  if (state !== "open")
    await createOnboardingGrant(
      unit,
      { days, reason: m.console_signup_grant_reason() },
      writeOptions(`${key}-grant`),
    );
  const known = await everyPage((cursor) =>
    ok(listStaff({ limit: 200, cursor }, inUnit(unit, readOptions))),
  );
  const write = (part: string) =>
    inUnit(unit, readOptions, { "Idempotency-Key": `${key}-${part}` });
  const staff =
    known.find((item) => item.fullName === person.fullName) ??
    (await ok(
      createStaff(
        { ...person, assignment: { position: "operator", startsOn: formatIsoDate(new Date()) } },
        write("staff"),
      ),
    ));
  return createInvitation(
    { email: person.email, roles: ["operator"], staffId: staff.id },
    write("invite"),
  );
}
