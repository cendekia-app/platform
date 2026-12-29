import {
  type Signup,
  type SignupRequest,
  type SignupRequestModulesItem,
  SignupUnitLevel,
} from "@cendekia/api-client/billing";
import { phoneNumber } from "@cendekia/core/identity";
import { levelInfo } from "@cendekia/core/organization";

export type DraftUnit = {
  /** Keeps a row's fields in place while others are added or removed. */
  key: string;
  level: SignupUnitLevel;
  name: string;
  npsn: string;
  nsm: string;
  students: string;
};

/** The form while it is being filled in. Who to contact stays out of it, so nothing personal is stored in the tab. */
export type Draft = {
  foundation: string;
  units: DraftUnit[];
  plan: string;
  needs: SignupRequestModulesItem[];
  note: string;
};

export const maxUnits = 10;

/** What a school can sign up as. The contract decides: it leaves out the office of a foundation, which teaches nobody. */
export const levelOptions = Object.values(SignupUnitLevel).map((value) => ({
  value,
  label: levelInfo(value).label,
}));
const place = "cendekia.sign-up";

export const newUnit = (): DraftUnit => ({
  key: crypto.randomUUID(),
  level: "sd",
  name: "",
  npsn: "",
  nsm: "",
  students: "",
});

const empty = (): Draft => ({ foundation: "", units: [newUnit()], plan: "", needs: [], note: "" });

/** What was typed before signing in, which reloads the page. */
export function readDraft(): Draft {
  try {
    const kept = JSON.parse(sessionStorage.getItem(place) ?? "null") as Draft | null;
    return kept?.units?.length ? kept : empty();
  } catch {
    return empty();
  }
}

export function keepDraft(draft: Draft) {
  try {
    sessionStorage.setItem(place, JSON.stringify(draft));
  } catch {
    // A tab without storage only loses the draft at sign-in.
  }
}

export function forgetDraft() {
  try {
    sessionStorage.removeItem(place);
  } catch {
    // Nothing was kept.
  }
}

export const draftOf = (request: Signup): Draft => ({
  foundation: request.foundationName,
  plan: request.planCode,
  needs: request.modules,
  note: request.note ?? "",
  units: request.units.map((unit) => ({
    ...newUnit(),
    ...unit,
    npsn: unit.npsn ?? "",
    nsm: unit.nsm ?? "",
    students: String(unit.students),
  })),
});

/** "1.250" as people write it; undefined when it is not a number of students. */
export function studentCount(typed: string): number | undefined {
  const digits = typed.replace(/[\s.]/g, "");
  const count = /^\d{1,6}$/.test(digits) ? Number(digits) : 0;
  return count >= 1 && count <= 100_000 ? count : undefined;
}

/** Schools under the Ministry of Religious Affairs may know their NSM better than their NPSN. */
export const hasNsm = (level: SignupUnitLevel) => levelInfo(level).ministry === "kemenag";

export function requestOf(
  draft: Draft,
  contact: { name: string; role: string; phone: string },
  request?: Pick<Signup, "id" | "version">,
): SignupRequest {
  return {
    signupId: request?.id,
    version: request?.version,
    foundationName: draft.foundation.trim(),
    planCode: draft.plan,
    modules: draft.needs,
    note: draft.note.trim() || undefined,
    contact: {
      name: contact.name.trim(),
      role: contact.role.trim(),
      phone: phoneNumber(contact.phone),
    },
    units: draft.units.map(({ level, name, npsn, nsm, students }) => ({
      level,
      name: name.trim(),
      npsn: npsn.trim().toUpperCase() || undefined,
      nsm: hasNsm(level) ? nsm.trim() || undefined : undefined,
      students: studentCount(students) ?? 0,
    })),
  };
}
