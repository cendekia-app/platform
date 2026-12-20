import { m } from "@cendekia/i18n/messages";

import type { SavingsAccountOption } from "./savings-repository";

export type AccountChoice = { label: string; id: string };

/**
 * What the wali kelas picks from: each student of the class as one line, "Aisyah Putri · 4A · NIS 4101" (without the
 * NIS while the API does not carry it, and the bare name without a class). Two students that read the same get a number, so a line always names one account.
 */
export function accountChoices(accounts: readonly SavingsAccountOption[]): AccountChoice[] {
  const used = new Set<string>();
  return accounts.map((a) => {
    const base = !a.classGroup
      ? a.studentName
      : a.nis
        ? m.deposit_account_option({ name: a.studentName, classGroup: a.classGroup, nis: a.nis })
        : m.deposit_student_option({ name: a.studentName, classGroup: a.classGroup });
    // A number is added until the label is free, so it never equals a label emitted for another student.
    let label = base;
    for (let n = 2; used.has(label); n++) label = `${base} (${n})`;
    used.add(label);
    return { id: a.id, label };
  });
}
