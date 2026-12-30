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
  setExamItemRubric,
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
import { atVersion, idempotent } from "~/api/unit-requests";
import { fromBase64, toBase64 } from "~/lib/bytes";

type Ref = { id: string; version: number };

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
    (await ok<ExamQuestionPage>(createExamQuestions({ items }, idempotent(unit, key)))).items,
  saveQuestion: (unit: string, question: Ref, body: ExamQuestionUpdate) =>
    ok<ExamQuestion>(updateExamQuestion(question.id, body, atVersion(unit, question.version))),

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
    ok<ExamPaper>(createExamPaper(body, idempotent(unit, key))),
  savePaper: (unit: string, paper: Ref, body: ExamPaperUpdate) =>
    ok<ExamPaper>(saveExamPaper(paper.id, body, atVersion(unit, paper.version))),
  finalize: (unit: string, paper: Ref) =>
    ok<ExamPaper>(finalizeExamPaper(paper.id, atVersion(unit, paper.version))),
  reopen: (unit: string, paper: Ref) =>
    ok<ExamPaper>(reopenExamPaper(paper.id, atVersion(unit, paper.version))),
  discardPaper: (unit: string, paper: Ref) =>
    discardExamPaper(paper.id, atVersion(unit, paper.version)),

  addSitting: (unit: string, key: string, paper: string, body: ExamSittingForm) =>
    ok<ExamSitting>(createExamSitting(paper, body, idempotent(unit, key))),
  sitting: (unit: string, id: string) => ok<ExamSitting>(getExamSitting(id, json(unit))),
  arrange: (unit: string, sitting: Ref, body: ExamArrangement) =>
    ok<ExamSitting>(updateExamSitting(sitting.id, body, atVersion(unit, sitting.version))),
  progress: (unit: string, id: string) => ok<ExamProgress>(getExamProgress(id, json(unit))),
  extend: (unit: string, sitting: Ref, body: ExamExtraTime) =>
    ok<ExamProgress>(extendExamTime(sitting.id, body, atVersion(unit, sitting.version))),
  release: (unit: string, sitting: Ref, studentId: string) =>
    ok<ExamProgress>(releaseExamSeat(sitting.id, { studentId }, atVersion(unit, sitting.version))),
  browserFile: async (unit: string) => {
    const { file } = await ok<ExamBrowserFile>(getExamBrowserFile(json(unit)));
    return new Blob([fromBase64(file)], {
      type: "application/seb",
    });
  },
  events: (unit: string, id: string, student: string) =>
    ok<ExamSeatEvents>(listExamSeatEvents(id, student, json(unit))),
  discardSitting: (unit: string, sitting: Ref) =>
    discardExamSitting(sitting.id, atVersion(unit, sitting.version)),
  saveAnswers: (unit: string, sitting: Ref, body: ExamAnswerChanges) =>
    ok<ExamSitting>(saveExamAnswers(sitting.id, body, atVersion(unit, sitting.version))),
  setRubric: (unit: string, sitting: Ref, number: number, rubricId: string | undefined) =>
    ok<ExamSitting>(
      setExamItemRubric(
        sitting.id,
        number,
        rubricId ? { rubricId } : {},
        atVersion(unit, sitting.version),
      ),
    ),
  send: (unit: string, sitting: Ref, body: ExamResultForm) =>
    ok<ExamResultsSent>(sendExamResults(sitting.id, body, atVersion(unit, sitting.version))),
  analysis: (unit: string, paper: string, sittingId?: string) =>
    ok<ExamAnalysis>(getExamAnalysis(paper, sittingId ? { sittingId } : {}, json(unit))),
};
