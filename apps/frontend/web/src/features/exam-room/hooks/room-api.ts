import {
  finishStudentExam,
  reportStudentAway,
  saveStudentAnswer,
  startStudentExam,
  type StudentExam,
  type StudentExamRoom,
} from "@cendekia/api-client/exam";

import { ok } from "~/api/desk-requests";
import { isClientError } from "~/api/errors";

import type { Outcome } from "../model/outbox";

/** After this long a request counts as lost, so a weak connection does not hold back the next try. */
const longestWait = 10_000;

const about = (child: string) => ({
  cache: "no-store" as const,
  headers: { "X-Child-ID": child },
});

/** Refusals that say nothing about the answer: a sign-in that ran out, a slow or busy server. */
const passing = new Set([401, 408, 429]);

export const startExam = (child: string, exam: string, code: string) =>
  ok<StudentExamRoom>(startStudentExam(exam, { code }, about(child)));

export const finishExam = (child: string, exam: string) =>
  ok<StudentExam>(finishStudentExam(exam, about(child)));

export async function sendAnswer(
  child: string,
  exam: string,
  question: string,
  answer: string,
): Promise<Outcome> {
  try {
    const signal = AbortSignal.timeout(longestWait);
    await saveStudentAnswer(exam, question, { answer }, { ...about(child), signal });
    return "sent";
  } catch (error) {
    return isClientError(error) && !passing.has(error.status) ? "refused" : "again";
  }
}

/** Only counts; a report that is lost changes nothing for the student. */
export const reportAway = (child: string, exam: string) =>
  reportStudentAway(exam, { ...about(child), keepalive: true }).catch(() => undefined);
