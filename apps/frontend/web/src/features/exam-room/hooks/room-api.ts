import {
  finishStudentExam,
  openStudentExamFile,
  reportStudentPresence,
  saveStudentAnswer,
  startStudentExam,
  type StudentExam,
  type StudentExamFile,
  type StudentExamHappened,
  type StudentExamPresence,
  type StudentExamRoom,
  type StudentExamSheet,
} from "@cendekia/api-client/exam";

import { ok } from "~/api/desk-requests";
import { isClientError, problemCode } from "~/api/errors";

import type { Outcome } from "../model/outbox";
import { proof, sealKey, unseal } from "./device";

/** After this long a request counts as lost, so a weak connection does not hold back the next try. */
const longestWait = 10_000;

const about = (child: string) => ({
  cache: "no-store" as const,
  headers: { "X-Child-ID": child },
});

/** Refusals that say nothing about the answer: a sign-in that ran out, a slow or busy server, a locked exam. */
const passing = new Set([401, 408, 429]);
const waiting = new Set(["exam-held", "exam-moved"]);

/** The exam as the server let this page in, with its questions opened. */
export type OpenRoom = StudentExamSheet & { exam: StudentExam };

export async function startExam(
  child: string,
  exam: string,
  code: string,
  browser: string,
): Promise<OpenRoom> {
  const seal = await sealKey();
  const device = await proof("start", exam, seal, code, browser);
  const room = await ok<StudentExamRoom>(
    startStudentExam(exam, { ...device, seal, code, proof: browser }, about(child)),
  );
  const sheet = new TextDecoder().decode(await unseal(room.sealed, exam));
  return { ...(JSON.parse(sheet) as StudentExamSheet), exam: room.exam };
}

/** A picture or a sound of the exam, only for this page. */
export async function openFile(child: string, exam: string, file: string) {
  const seal = await sealKey();
  const device = await proof("file", exam, file, seal);
  const { mediaType, sealed } = await ok<StudentExamFile>(
    openStudentExamFile(exam, file, { ...device, seal }, about(child)),
  );
  return new Blob([await unseal(sealed, exam)], { type: mediaType });
}

export const finishExam = async (child: string, exam: string) =>
  ok<StudentExam>(finishStudentExam(exam, await proof("finish", exam), about(child)));

export async function sendAnswer(
  child: string,
  exam: string,
  question: string,
  answer: string,
): Promise<Outcome> {
  try {
    const device = await proof("answer", exam, question, answer);
    const signal = AbortSignal.timeout(longestWait);
    await saveStudentAnswer(exam, question, { ...device, answer }, { ...about(child), signal });
    return "sent";
  } catch (error) {
    const later =
      !isClientError(error) || passing.has(error.status) || waiting.has(problemCode(error) ?? "");
    return later ? "again" : "refused";
  }
}

/** Says that the student is there and what happened; the answer says whether they may go on. */
export async function reportPresence(child: string, exam: string, events: StudentExamHappened[]) {
  const words = events.flatMap(({ id, kind, seconds }) => [id, kind, `${seconds ?? ""}`]);
  const device = await proof("presence", exam, ...words);
  return ok<StudentExamPresence>(
    reportStudentPresence(exam, { ...device, events }, { ...about(child), keepalive: true }),
  );
}
