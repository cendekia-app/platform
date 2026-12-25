import {
  finishStudentExam,
  reportStudentPresence,
  saveStudentAnswer,
  startStudentExam,
  type StudentExam,
  type StudentExamHappened,
  type StudentExamPresence,
  type StudentExamRoom,
} from "@cendekia/api-client/exam";

import { ok } from "~/api/desk-requests";
import { isClientError, problemCode } from "~/api/errors";

import type { Outcome } from "../model/outbox";

/** After this long a request counts as lost, so a weak connection does not hold back the next try. */
const longestWait = 10_000;

const about = (child: string) => ({
  cache: "no-store" as const,
  headers: { "X-Child-ID": child },
});

/** Refusals that say nothing about the answer: a sign-in that ran out, a slow or busy server, a locked exam. */
const passing = new Set([401, 408, 429]);
const waiting = new Set(["exam-held", "exam-moved"]);

/** Names this tab, so the server knows when a student goes on somewhere else. A reload keeps the name. */
function device() {
  const key = "exam-device";
  try {
    const known = sessionStorage.getItem(key);
    if (known) return known;
    const made = crypto.randomUUID();
    sessionStorage.setItem(key, made);
    return made;
  } catch {
    return unstored;
  }
}
const unstored = crypto.randomUUID();

export const startExam = (child: string, exam: string, code: string, proof: string) =>
  ok<StudentExamRoom>(startStudentExam(exam, { code, proof, device: device() }, about(child)));

export const finishExam = (child: string, exam: string) =>
  ok<StudentExam>(finishStudentExam(exam, { device: device() }, about(child)));

export async function sendAnswer(
  child: string,
  exam: string,
  question: string,
  answer: string,
): Promise<Outcome> {
  try {
    const signal = AbortSignal.timeout(longestWait);
    await saveStudentAnswer(
      exam,
      question,
      { answer, device: device() },
      { ...about(child), signal },
    );
    return "sent";
  } catch (error) {
    const later =
      !isClientError(error) || passing.has(error.status) || waiting.has(problemCode(error) ?? "");
    return later ? "again" : "refused";
  }
}

/** Says that the student is there and what happened; the answer says whether they may go on. */
export const reportPresence = (child: string, exam: string, events: StudentExamHappened[]) =>
  ok<StudentExamPresence>(
    reportStudentPresence(exam, { device: device(), events }, { ...about(child), keepalive: true }),
  );
