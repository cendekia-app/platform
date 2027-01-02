import type {
  CreateStudentRequest,
  Student,
  UpdateStudentRequest,
} from "@cendekia/api-client/people";
import {
  createStudentBodyNisRegExp,
  createStudentBodyNisnRegExp,
  createStudentBodyNikRegExp,
  createStudentBodyAdmissionThreeOriginNpsnRegExp,
} from "@cendekia/contracts/people";
import { m } from "@cendekia/i18n/messages";
import { isDate } from "@cendekia/ui/lib/calendar";

import type { BiodataAccess } from "./biodata";

export type Access = {
  list: boolean;
  read: boolean;
  edit: boolean;
  create: boolean;
  classes: boolean;
  /** May ask for the full NIK; each request is recorded. */
  reveal: boolean;
  transfer: boolean;
  graduate: boolean;
  withdraw: boolean;
  reinstate: boolean;
  /** Absent where the school has no student accounts or the person may not look after them. */
  account?: StudentAccountAccess;
  /** Absent where the school has no long biodata or the person may not read it. */
  biodata?: BiodataAccess;
};
export type StudentAccountAccess = { invite: boolean; end: boolean; recordConsent: boolean };
export function initial(data?: Student) {
  return {
    fullName: data?.fullName ?? "",
    gender: data?.gender ?? "",
    birthDate: data?.birthDate ?? "",
    birthPlace: data?.birthPlace ?? "",
    nis: data?.nis ?? "",
    nisn: data?.nisn ?? "",
    nik: "",
    address: data?.address ?? "",
    kind: "new",
    originSchoolName: "",
    originNpsn: "",
  };
}
export type Fields = ReturnType<typeof initial>;
export type Problems = Partial<Record<keyof Fields, string>>;

export function validate(f: Fields, today: string) {
  const errors: Problems = {};
  if (!f.fullName.trim()) errors.fullName = m.pupil_bad_name();
  if (!f.gender) errors.gender = m.pupil_bad_gender();
  const oldest = String(Number(today.slice(0, 4)) - 30) + today.slice(4);
  if (!isDate(f.birthDate) || f.birthDate < oldest || f.birthDate > today)
    errors.birthDate = m.pupil_bad_birth();
  if (f.nis && !createStudentBodyNisRegExp.test(f.nis)) errors.nis = m.pupil_bad_nis();
  if (f.nisn && !createStudentBodyNisnRegExp.test(f.nisn)) errors.nisn = m.pupil_bad_nisn();
  if (f.nik && !createStudentBodyNikRegExp.test(f.nik)) errors.nik = m.pupil_bad_nik();
  return f.kind === "transfer_in" ? { ...errors, ...originProblems(f) } : errors;
}
function originProblems(f: Fields) {
  const errors: Problems = {};
  if (!f.originSchoolName.trim()) errors.originSchoolName = m.pupil_bad_name();
  if (f.originNpsn && !createStudentBodyAdmissionThreeOriginNpsnRegExp.test(f.originNpsn))
    errors.originNpsn = m.pupil_bad_npsn();
  return errors;
}
export function creation(f: Fields, ack: boolean): CreateStudentRequest {
  return {
    fullName: f.fullName.trim(),
    gender: f.gender === "female" ? "female" : "male",
    birthDate: f.birthDate,
    birthPlace: f.birthPlace.trim() || undefined,
    nis: f.nis || undefined,
    nisn: f.nisn || undefined,
    nik: f.nik || undefined,
    address: f.address.trim() || undefined,
    admission:
      f.kind === "transfer_in"
        ? {
            kind: "transfer_in",
            originSchoolName: f.originSchoolName.trim(),
            originNpsn: f.originNpsn || undefined,
          }
        : { kind: "new" },
    acknowledgePossibleDuplicate: ack || undefined,
  };
}
export function changes(f: Fields, data: Student) {
  const patch: Partial<UpdateStudentRequest> = {};
  if (f.fullName.trim() !== data.fullName) patch.fullName = f.fullName.trim();
  if ((f.gender === "female" || f.gender === "male") && f.gender !== data.gender)
    patch.gender = f.gender;
  if (f.birthDate !== data.birthDate) patch.birthDate = f.birthDate;
  for (const k of ["birthPlace", "address", "nis", "nisn"] as const) {
    if (f[k] !== (data[k] ?? "")) patch[k] = f[k].trim() || null;
  }
  if (f.nik) patch.nik = f.nik;
  return patch;
}
