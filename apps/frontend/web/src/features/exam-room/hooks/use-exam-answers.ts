import type { StudentExamQuestion } from "@cendekia/api-client/exam";
import { useEffect, useState, useSyncExternalStore } from "react";

import { readExamDraft, saveExamDraft } from "~/lib/exam-drafts";

import { given, isText } from "../model/answer";
import { createOutbox } from "../model/outbox";
import { sendAnswer } from "./room-api";

/** How long after the last key a text is sent. */
const typingPause = 800;

/** What a student answered. Every answer goes to the server at once and stays on the device until it is there. */
export function useExamAnswers(
  child: string,
  exam: string,
  questions: readonly StudentExamQuestion[],
) {
  const [draft] = useState(() => readExamDraft(child, exam));
  const [answers, setAnswers] = useState<Readonly<Record<string, string>>>(() =>
    Object.fromEntries(questions.map((one) => [one.id, draft.waiting[one.id] ?? given(one)])),
  );
  const [unsure, setUnsure] = useState<readonly string[]>(draft.unsure);
  const [box] = useState(() =>
    createOutbox({
      waiting: draft.waiting,
      send: (question, answer) => sendAnswer(child, exam, question, answer),
    }),
  );
  const { waiting, stuck, refused } = useSyncExternalStore(box.subscribe, box.state);
  useEffect(
    () => saveExamDraft(child, exam, { waiting, unsure: [...unsure] }),
    [child, exam, waiting, unsure],
  );
  useEffect(() => {
    const send = () => void box.flush();
    send();
    window.addEventListener("online", send);
    return () => window.removeEventListener("online", send);
  }, [box]);
  const waits = Object.keys(waiting).length;
  return {
    answers,
    unsure,
    /** How many answers the server does not have yet. */
    waits,
    stuck,
    refused,
    flush: box.flush,
    answer({ id, kind }: StudentExamQuestion, value: string) {
      setAnswers((now) => ({ ...now, [id]: value }));
      box.put(id, value, isText(kind) ? typingPause : 0);
    },
    doubt: (id: string) =>
      setUnsure((now) => (now.includes(id) ? now.filter((one) => one !== id) : [...now, id])),
  };
}

export type ExamAnswers = ReturnType<typeof useExamAnswers>;
