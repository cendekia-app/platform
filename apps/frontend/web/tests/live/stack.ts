import { type Browser, devices } from "@playwright/test";

import { failOnDefects, watchLayout } from "./layout";

/** The school TestLiveStack seeded (apps/backend/tests/live/seed_test.go). */
export interface School {
  mts: Record<360 | 1280, { unit: string; semester: string; classId: string }>;
  attendanceDay?: string;
  attendanceWidth?: 360 | 1280;
  foundation: string;
  units: [string, string];
  accounts: Record<Role, string>;
  classes: Record<string, string>;
  students: Record<
    string,
    { name: string; guardian: string; studentId: string; accountId: string }[]
  >;
  /** Two units of another foundation whose school year ended yesterday, one per screen width. */
  closing: [string, string];
  /** A kindergarten of its own foundation, with the classes TK A and TK B. */
  preschool: string;
  /** An MI of its own foundation, with the classes MI 5 and MI 6. */
  madrasah: string;
  /** An MDT Ula of its own foundation, with the classes Ula 1 and Ula 2. */
  diniyah: string;
  /** A pesantren of its own foundation, with the classes Wustha 1 and Wustha 2 and no dormitory. */
  pesantren: string;
  /** A primary school of its own foundation, with the classes 3 Anggrek and 3 Dahlia and no learning plan. */
  inclusive: string;
  /** A PKBM of its own foundation, with the classes Kelas 7 and Kelas 8 and no programme. */
  course: string;
  /** An MTs of its own foundation, with the classes VII Khadijah and VIII Aisyah. It keeps pocket money and has no stall. */
  canteen: string;
  /** An SMP of its own foundation, with the classes VII Ibnu Sina and VIII Al Farabi, whose cooperative earned a profit last year. */
  coop: string;
  /** An SMK of its own foundation, with the classes XI Otomotif and XII Otomotif and no partner. */
  vocational: string;
  /** An SMP with a foreign curriculum, of its own foundation, with the classes Year 8 Maple and Year 9 Cedar. */
  international: string;
  /** The office of a foundation, and the school of the same foundation. Both keep books. */
  office: string;
  paying: string;
  /** The primary school beside the kindergarten, and the office of their foundation. */
  nextSchool: string;
  nextOffice: string;
  guardianPin: string;
}

export type Role =
  | `mts_${360 | 1280}_${"operator" | "teacher" | "teller" | "treasurer" | "principal"}`
  | "operator"
  | "treasurer"
  | "teller"
  | "homeroom_teacher"
  | "principal"
  | "smp_principal"
  | "foundation_board"
  | "console"
  | "closing_operator"
  | "closing_principal"
  | "teacher"
  | "counselor"
  | "librarian"
  | "homeroom_4b"
  | "guardian"
  | "second_guardian"
  | "gate_guardian"
  | "gate_second_guardian"
  | "pay_guardian"
  | "pay_second_guardian"
  | "student"
  | "second_student"
  | "applicant"
  | "second_applicant"
  | "visitor"
  | "tk_operator"
  | "tk_teacher"
  | "tk_guardian"
  | "tk_second_guardian"
  | "mi_operator"
  | "mi_principal"
  | "mi_student"
  | "mi_second_student"
  | "mi_teacher"
  | "mi_guardian"
  | "mi_second_guardian"
  | "mdt_operator"
  | "mdt_teacher"
  | "mdt_principal"
  | "mdt_guardian"
  | "mdt_second_guardian"
  | "psn_operator"
  | "psn_caretaker"
  | "psn_keeper"
  | "psn_principal"
  | "psn_guardian"
  | "psn_second_guardian"
  | "ink_operator"
  | "ink_teacher"
  | "ink_support"
  | "ink_principal"
  | "ink_guardian"
  | "ink_second_guardian"
  | "lkp_operator"
  | "lkp_tutor"
  | "lkp_principal"
  | "lkp_guardian"
  | "lkp_second_guardian"
  | "lkp_student"
  | "lkp_second_student"
  | "ktn_operator"
  | "ktn_keeper"
  | "ktn_cashier"
  | "ktn_treasurer"
  | "ktn_principal"
  | "ktn_guardian"
  | "ktn_second_guardian"
  | "ride_ktn_guardian"
  | "ride_ktn_second_guardian"
  | "kop_operator"
  | "kop_officer"
  | "kop_supervisor"
  | "kop_member"
  | "kop_principal"
  | "kop_guardian"
  | "kop_second_guardian"
  | "smk_operator"
  | "smk_teacher"
  | "smk_colleague"
  | "smk_principal"
  | "smk_guardian"
  | "smk_second_guardian"
  | "smk_student"
  | "smk_second_student"
  | "spk_operator"
  | "spk_teacher"
  | "spk_principal"
  | "spk_guardian"
  | "spk_second_guardian"
  | "office_treasurer"
  | "csr_treasurer"
  | "office_principal"
  | "csr_principal"
  | "csr_board"
  | "next_principal"
  | "tk_board";

function fromStack(name: string): unknown {
  const value = process.env[name];
  if (!value) throw new Error("Run TestLiveStack to start the live stack");
  return JSON.parse(value);
}

export const school = () => fromStack("LIVE_SCHOOL") as School;

/** An address in the range kept for tests (RFC 2544). */
const familyAddress = () =>
  `198.18.${[0, 0].map(() => Math.floor(Math.random() * 254) + 1).join(".")}`;

/**
 * A page signed in as role, at the role's own origin: the origin adds the session, so relative
 * page.goto and page.request calls act as that person. Close page.context() when done.
 */
export async function asRole(browser: Browser, role: Role, { width }: { width: number }) {
  const context = await browser.newContext({
    ...devices["Desktop Chrome"],
    baseURL: (fromStack("LIVE_ROLES") as Record<Role, string>)[role],
    viewport: { width, height: width < 600 ? 780 : 800 },
    serviceWorkers: "block",
    locale: "id-ID",
    // Each family sits at an address of its own (tests/live/gateway_test.go), as the limits on public forms and invitations expect.
    ...(/visitor|applicant|guardian|student/.test(role) && {
      extraHTTPHeaders: { "X-Live-Address": familyAddress() },
    }),
  });
  const page = await context.newPage();
  await watchLayout(page, failOnDefects(`${role} at ${width} px`));
  return page;
}
