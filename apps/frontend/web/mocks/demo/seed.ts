import type { CollectiveDeposit, DayClose, Handover } from "@cendekia/api-client/finance";

import { familyNames, femaleNames, maleNames } from "./names";
import { createRandom, type Random } from "./random";
import { appendToLedger } from "./savings";
import type { TenantScenario, UnitScenario } from "./scenario";

type Gender = "male" | "female";

type DemoUnit = Pick<UnitScenario, "key" | "name" | "level" | "modules"> & { id: string };
type DemoClassGroup = {
  id: string;
  unitId: string;
  gradeLevel: string;
  name: string;
  homeroomStaffId: string;
};
type DemoStaff = {
  id: string;
  unitId: string;
  fullName: string;
  gender: Gender;
  position: "principal" | "treasurer" | "teacher";
};
type DemoGuardian = {
  id: string;
  fullName: string;
  relationship: "mother" | "father" | "guardian";
};
/** A pupil with a school number (NIS) only: the demo never makes up a NISN or NIK. */
type DemoStudent = {
  id: string;
  unitId: string;
  nis: string;
  fullName: string;
  gender: Gender;
  guardianId: string;
};
type DemoEnrolment = { id: string; studentId: string; classGroupId: string };
type DemoSavingsAccount = { id: string; studentId: string };
/** One line of a savings ledger in integer rupiah; a correction is a new line with the opposite amount. */
export type DemoLedgerEntry = {
  id: string;
  accountId: string;
  amount: number;
  /** The entry this one reverses, for a correction. */
  reverses: string | null;
};
/** A recorded collective deposit, kept so a retry with the same key returns it instead of recording twice. */
type DemoDeposit = CollectiveDeposit & {
  id: string;
  unitId: string;
  idempotencyKey: string;
  note: string;
  amounts: ReadonlyMap<string, number>;
  total: number;
  count: number;
};

/** One tenant's records, related by id the way the backend relates them. */
export type DemoData = {
  tenantId: string;
  foundation: string | null;
  agreement: TenantScenario["agreement"];
  units: DemoUnit[];
  classGroups: DemoClassGroup[];
  staff: DemoStaff[];
  guardians: DemoGuardian[];
  students: DemoStudent[];
  enrolments: DemoEnrolment[];
  savingsAccounts: DemoSavingsAccount[];
  /** Frozen: lines are only ever appended (appendToLedger). */
  ledger: readonly DemoLedgerEntry[];
  deposits: DemoDeposit[];
  closes?: (DayClose & { unitId: string; key: string })[];
  handovers?: (Handover & { unitId: string; key: string })[];
};

/** Roughly one pupil in ten has a sibling in the same unit and shares their guardian. */
const SIBLING_SHARE = 0.1;

function person(random: Random, gender: Gender, familyName = random.pick(familyNames)) {
  const given = random.pick(gender === "female" ? femaleNames : maleNames);
  return { fullName: `${given} ${familyName}`, familyName };
}

/** The level's digit in a NIS: entry year, level, then the pupil's number in the unit ("2610042"). */
const LEVEL_DIGIT: Record<UnitScenario["level"], number> = {
  tk: 0,
  ra: 0,
  sd: 1,
  mi: 1,
  smp: 2,
  mts: 2,
  sma: 3,
  ma: 3,
  smk: 4,
  pesantren: 5,
  mdt_ula: 5,
  mdt_wustha: 5,
  mdt_ulya: 5,
  pkbm: 6,
  lkp: 6,
  office: 5,
};

/** Opening savings: up to three past deposits per pupil, each a multiple of Rp5.000 up to Rp100.000. */
const OPENING_DEPOSITS = 4;
const DEPOSIT_STEP = 5000;

/** Splits a roll over class groups as evenly as it goes: sizes differ by at most one. */
function rollSizes(students: number, classGroups: number): number[] {
  const base = Math.floor(students / classGroups);
  return Array.from({ length: classGroups }, (_, i) => base + (i < students % classGroups ? 1 : 0));
}

/**
 * Builds a tenant's records from its scenario. Pure and deterministic: the same scenario gives the same records, and
 * each unit draws from its own stream, so changing one unit leaves the others as they were.
 */
export function seedTenant(tenant: TenantScenario, schoolYear: string): DemoData {
  const random = createRandom(tenant.seed);
  const entryYear = schoolYear.slice(2, 4);
  const ledger: DemoLedgerEntry[] = [];
  const data: DemoData = {
    tenantId: tenant.id,
    foundation: tenant.foundation,
    agreement: tenant.agreement,
    units: [],
    classGroups: [],
    staff: [],
    guardians: [],
    students: [],
    enrolments: [],
    savingsAccounts: [],
    ledger: [],
    deposits: [],
  };
  for (const scenario of tenant.units) {
    const r = random.fork(scenario.key);
    const unit: DemoUnit = {
      id: r.uuid(),
      key: scenario.key,
      name: scenario.name,
      level: scenario.level,
      modules: scenario.modules,
    };
    data.units.push(unit);

    const staff = Array.from({ length: scenario.staff }, (_, i): DemoStaff => {
      const gender: Gender = r.next() < 0.6 ? "female" : "male";
      const position = i === 0 ? "principal" : i === 1 ? "treasurer" : "teacher";
      return {
        id: r.uuid(),
        unitId: unit.id,
        fullName: person(r, gender).fullName,
        gender,
        position,
      };
    });
    data.staff.push(...staff);
    const teachers = staff.filter((s) => s.position === "teacher");

    const groups = scenario.gradeLevels.flatMap((level) =>
      level.classGroups.map((name) => ({ gradeLevel: level.name, name })),
    );
    const sizes = rollSizes(scenario.students, groups.length);
    let nis = 0;
    // Siblings carry their family name with the guardian they share.
    const families: { guardianId: string; familyName: string }[] = [];

    groups.forEach((group, groupIndex) => {
      const classGroup: DemoClassGroup = {
        id: r.uuid(),
        unitId: unit.id,
        ...group,
        homeroomStaffId: teachers[groupIndex]!.id,
      };
      data.classGroups.push(classGroup);

      for (let i = 0; i < sizes[groupIndex]!; i++) {
        const gender: Gender = r.next() < 0.5 ? "female" : "male";
        let family = families.length && r.next() < SIBLING_SHARE ? r.pick(families) : undefined;
        if (!family) {
          const roll = r.next();
          const relationship = roll < 0.5 ? "mother" : roll < 0.9 ? "father" : "guardian";
          const guardianGender = relationship === "mother" || r.next() < 0.5 ? "female" : "male";
          const guardian = person(r, relationship === "father" ? "male" : guardianGender);
          family = { guardianId: r.uuid(), familyName: guardian.familyName };
          families.push(family);
          data.guardians.push({ id: family.guardianId, fullName: guardian.fullName, relationship });
        }
        const student: DemoStudent = {
          id: r.uuid(),
          unitId: unit.id,
          nis: `${entryYear}${LEVEL_DIGIT[scenario.level]}${String(++nis).padStart(4, "0")}`,
          fullName: person(r, gender, family.familyName).fullName,
          gender,
          guardianId: family.guardianId,
        };
        data.students.push(student);
        data.enrolments.push({ id: r.uuid(), studentId: student.id, classGroupId: classGroup.id });
      }
    });

    if (!scenario.modules.finance?.includes("savings")) continue;
    // Its own stream, so switching Tabungan on or off leaves the unit's people unchanged.
    const s = random.fork(`${scenario.key}:savings`);
    for (const student of data.students.filter((x) => x.unitId === unit.id)) {
      const account = { id: s.uuid(), studentId: student.id };
      data.savingsAccounts.push(account);
      for (let i = s.int(OPENING_DEPOSITS); i > 0; i--) {
        const amount = (1 + s.int(20)) * DEPOSIT_STEP;
        ledger.push({ id: s.uuid(), accountId: account.id, amount, reverses: null });
      }
    }
  }

  return { ...data, ledger: appendToLedger([], ledger) };
}
