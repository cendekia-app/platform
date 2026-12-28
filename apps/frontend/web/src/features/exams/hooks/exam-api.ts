import {
  createExamFile,
  createExamPaper,
  createExamQuestions,
  createExamSitting,
  discardExamPaper,
  discardExamSitting,
  extendExamTime,
  finalizeExamPaper,
  getExamAnalysis,
  getExamBrowserFile,
  getExamFile,
  getExamPaper,
  getExamProgress,
  getExamSitting,
  listExamPapers,
  listExamSeatEvents,
  listExamQuestions,
  releaseExamSeat,
  reopenExamPaper,
  saveExamAnswers,
  saveExamPaper,
  sendExamResults,
  updateExamQuestion,
  updateExamSitting,
  type ExamAnalysis,
  type ExamAnswerChanges,
  type ExamArrangement,
  type ExamBrowserFile,
  type ExamExtraTime,
  type ExamFile,
  type ExamFileLine,
  type ExamPaper,
  type ExamPaperForm,
  type ExamPaperPage,
  type ExamPaperUpdate,
  type ExamProgress,
  type ExamQuestion,
  type ExamQuestionForm,
  type ExamQuestionPage,
  type ExamQuestionUpdate,
  type ExamResultForm,
  type ExamResultsSent,
  type ExamSeatEvents,
  type ExamSitting,
  type ExamSittingForm,
  type ListExamQuestionsParams,
} from "@cendekia/api-client/exam";

import { json, ok } from "~/api/desk-requests";
import { fromBase64, toBase64 } from "~/lib/bytes";

type Ref = { id: string; version: number };

const at = (unit: string, { version }: Ref) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});
/** A retry after a lost answer carries the same key, so nothing is added twice. */
const once = (unit: string, key: string) => ({
  headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
});

export type QuestionFilter = Pick<
  ListExamQuestionsParams,
  "subjectId" | "grade" | "kind" | "q" | "mine" | "archived"
>;

export const keys = {
  questions: (unit: string) => ["exam", unit, "questions"],
  papers: (unit: string) => ["exam", unit, "papers"],
  paper: (unit: string, id: string) => ["exam", unit, "paper", id],
  sitting: (unit: string, id: string) => ["exam", unit, "sitting", id],
  progress: (unit: string, id: string) => ["exam", unit, "progress", id],
  events: (unit: string, id: string, student: string) => ["exam", unit, "events", id, student],
  analysis: (unit: string, paper: string, sitting?: string) => [
    "exam",
    unit,
    "analysis",
    paper,
    sitting,
  ],
};

export const examApi = {
  questions: (unit: string, filter: QuestionFilter, cursor?: string) =>
    ok<ExamQuestionPage>(
      listExamQuestions({ ...filter, limit: 50, ...(cursor ? { cursor } : {}) }, json(unit)),
    ),
  addQuestions: async (unit: string, key: string, items: ExamQuestionForm[]) =>
    (await ok<ExamQuestionPage>(createExamQuestions({ items }, once(unit, key)))).items,
  saveQuestion: (unit: string, question: Ref, body: ExamQuestionUpdate) =>
    ok<ExamQuestion>(updateExamQuestion(question.id, body, at(unit, question))),

  addFile: async (unit: string, file: Blob) => {
    const data = toBase64(await file.arrayBuffer());
    return ok<ExamFileLine>(createExamFile({ data }, json(unit)));
  },
  file: async (unit: string, id: string) => {
    const { data, mediaType } = await ok<ExamFile>(getExamFile(id, json(unit)));
    return new Blob([fromBase64(data)], { type: mediaType });
  },

  papers: (unit: string, cursor?: string) =>
    ok<ExamPaperPage>(listExamPapers({ limit: 50, ...(cursor ? { cursor } : {}) }, json(unit))),
  paper: (unit: string, id: string) => ok<ExamPaper>(getExamPaper(id, json(unit))),
  addPaper: (unit: string, key: string, body: ExamPaperForm) =>
    ok<ExamPaper>(createExamPaper(body, once(unit, key))),
  savePaper: (unit: string, paper: Ref, body: ExamPaperUpdate) =>
    ok<ExamPaper>(saveExamPaper(paper.id, body, at(unit, paper))),
  finalize: (unit: string, paper: Ref) =>
    ok<ExamPaper>(finalizeExamPaper(paper.id, at(unit, paper))),
  reopen: (unit: string, paper: Ref) => ok<ExamPaper>(reopenExamPaper(paper.id, at(unit, paper))),
  discardPaper: (unit: string, paper: Ref) => discardExamPaper(paper.id, at(unit, paper)),

  addSitting: (unit: string, key: string, paper: string, body: ExamSittingForm) =>
    ok<ExamSitting>(createExamSitting(paper, body, once(unit, key))),
  sitting: (unit: string, id: string) => ok<ExamSitting>(getExamSitting(id, json(unit))),
  arrange: (unit: string, sitting: Ref, body: ExamArrangement) =>
    ok<ExamSitting>(updateExamSitting(sitting.id, body, at(unit, sitting))),
  progress: (unit: string, id: string) => ok<ExamProgress>(getExamProgress(id, json(unit))),
  extend: (unit: string, sitting: Ref, body: ExamExtraTime) =>
    ok<ExamProgress>(extendExamTime(sitting.id, body, at(unit, sitting))),
  release: (unit: string, sitting: Ref, studentId: string) =>
    ok<ExamProgress>(releaseExamSeat(sitting.id, { studentId }, at(unit, sitting))),
  browserFile: async (unit: string) => {
    const { file } = await ok<ExamBrowserFile>(getExamBrowserFile(json(unit)));
    return new Blob([fromBase64(file)], {
      type: "application/seb",
    });
  },
  events: (unit: string, id: string, student: string) =>
    ok<ExamSeatEvents>(listExamSeatEvents(id, student, json(unit))),
  discardSitting: (unit: string, sitting: Ref) => discardExamSitting(sitting.id, at(unit, sitting)),
  saveAnswers: (unit: string, sitting: Ref, body: ExamAnswerChanges) =>
    ok<ExamSitting>(saveExamAnswers(sitting.id, body, at(unit, sitting))),
  send: (unit: string, sitting: Ref, body: ExamResultForm) =>
    ok<ExamResultsSent>(sendExamResults(sitting.id, body, at(unit, sitting))),
  analysis: (unit: string, paper: string, sittingId?: string) =>
    ok<ExamAnalysis>(getExamAnalysis(paper, sittingId ? { sittingId } : {}, json(unit))),
};
