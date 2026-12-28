import type { SignupRequestModulesItem } from "@cendekia/api-client/billing";
import { m } from "@cendekia/i18n/messages";

/** The work a school can ask Cendekia for today, most asked first. */
export const needs: Partial<Record<SignupRequestModulesItem, () => string>> = {
  finance: m.signup_need_finance,
  grading: m.signup_need_grading,
  attendance: m.signup_need_attendance,
  academic: m.signup_need_academic,
  communication: m.signup_need_communication,
  admission: m.signup_need_admission,
  learning: m.signup_need_learning,
  exam: m.signup_need_exam,
  affairs: m.signup_need_affairs,
};

export const needLabel = (key: SignupRequestModulesItem) => needs[key]?.() ?? key;
