/** What narrows the log. An empty field does not narrow. */
export type Filter = {
  from: string;
  to: string;
  /** An account ID. */
  person: string;
  /** An audited action, "finance.deposit.create". */
  action: string;
  /** One record's ID: everything that happened to it. */
  record: string;
};

export type Person = { id: string; name: string };

export const noFilter: Filter = { from: "", to: "", person: "", action: "", record: "" };

export const isNarrowed = (filter: Filter) => Object.values(filter).some(Boolean);

/** The kinds of work a school can look for, in the order its staff do them. */
export const schoolActions = [
  "finance.deposit.create",
  "finance.withdrawal.create",
  "finance.withdrawal.approve",
  "finance.withdrawal.cancel",
  "finance.correction.create",
  "finance.correction.approve",
  "finance.deduction.create",
  "finance.deduction.approve",
  "finance.deduction.cancel",
  "finance.purpose.propose",
  "finance.purpose.approve",
  "finance.purpose_payment.create",
  "finance.purpose_payment.approve",
  "finance.handover.create",
  "finance.handover.count",
  "finance.handover.correct",
  "finance.handover.resolve",
  "finance.handover.cancel",
  "finance.shortage.settle",
  "finance.cash_transfer.create",
  "finance.day_close.create",
  "finance.day_close.lock",
  "finance.bank_account.create",
  "finance.account.create",
  "finance.account.update_status",
  "finance.savings_card.create",
  "finance.savings_card.block",
  "people.student.create",
  "people.student.update",
  "people.student.transfer",
  "people.student.graduate",
  "people.student.withdraw",
  "people.student.reinstate",
  "people.transfer.accept",
  "people.transfer.decline",
  "people.guardian.create",
  "people.guardian.update",
  "people.guardian.set_pin",
  "people.guardian.reset_pin",
  "people.guardian_link.create",
  "people.guardian_link.update",
  "people.guardian_link.end",
  "people.staff.create",
  "people.staff.update",
  "people.staff_assignment.create",
  "people.staff_assignment.update",
  "people.staff_assignment.end",
  "roster.school_year.create",
  "roster.school_year.update",
  "roster.school_year.activate",
  "roster.class_group.create",
  "roster.class_group.update",
  "roster.class_group.homeroom",
  "roster.class_group.archive",
  "roster.enrolment.create",
  "roster.enrolment.move",
  "roster.enrolment.cancel",
  "importer.import.commit",
  "org.unit.update",
  "org.official.create",
  "org.official.update",
  "org.official.cancel",
  "setting.policy.propose",
  "setting.policy.approve",
  "setting.numbering.update",
  "setting.custom_field.create",
  "setting.custom_field.update",
  "auth.invitation.create",
  "auth.invitation.resend",
  "auth.invitation.revoke",
  "auth.account.deactivate",
  "auth.account.reactivate",
  "auth.account.reset",
  "access.membership.create",
  "access.membership.update",
  "access.membership.revoke",
  "access.support_grant.create",
  "access.support_grant.revoke",
] as const;
