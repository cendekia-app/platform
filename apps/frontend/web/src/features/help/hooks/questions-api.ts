import {
  addToQuestion,
  askQuestion,
  getMyQuestion,
  listMyQuestions,
  type SupportQuestion,
  type SupportQuestions,
} from "@cendekia/api-client/billing";

import { json, ok } from "~/api/desk-requests";

import type { QuestionFields } from "../model/question";

/** Asks again while a question is on the screen, so an answer appears without a reload. */
const askAgain = 30_000;

const sending = (unit: string, key: string) => ({
  headers: { ...json(unit).headers, "Idempotency-Key": key },
});

export const questionKeys = {
  list: (unit: string) => ["questions", unit, "list"],
  one: (unit: string, id: string) => ["questions", unit, "one", id],
};

export const questionsQuery = (unit: string) => ({
  queryKey: questionKeys.list(unit),
  queryFn: () => ok<SupportQuestions>(listMyQuestions(json(unit))),
  refetchInterval: askAgain,
});

export const questionQuery = (unit: string, id: string) => ({
  queryKey: questionKeys.one(unit, id),
  queryFn: () => ok<SupportQuestion>(getMyQuestion(id, json(unit))),
  refetchInterval: askAgain,
});

export const ask = (unit: string, key: string, { subject, text, page }: QuestionFields) =>
  ok<SupportQuestion>(
    askQuestion({ subject, text, ...(page ? { page } : {}) }, sending(unit, key)),
  );

export const addMessage = (unit: string, id: string, key: string, text: string) =>
  ok<SupportQuestion>(addToQuestion(id, { text }, sending(unit, key)));
