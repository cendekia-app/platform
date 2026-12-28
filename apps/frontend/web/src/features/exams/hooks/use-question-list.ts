import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { usePrivateList } from "~/components/directory/use-private-list";

import type { Kind } from "../model/question";
import { examApi, keys, type QuestionFilter } from "./exam-api";

export type Shelf = "all" | "mine" | "archived";
type Asked = { subjectId: string | undefined; kind: Kind | undefined; shelf: Shelf };

const toFilter = ({ subjectId, kind, shelf }: Asked, term: string): QuestionFilter => ({
  ...(subjectId ? { subjectId } : {}),
  ...(kind ? { kind } : {}),
  ...(term ? { q: term } : {}),
  ...(shelf === "mine" ? { mine: true } : {}),
  ...(shelf === "archived" ? { archived: true } : {}),
});

/** One page of the question bank with its search and filters. */
export function useQuestionList(unit: string, subject?: string) {
  const list = usePrivateList();
  const [asked, setAsked] = useState<Asked>({ subjectId: subject, kind: undefined, shelf: "all" });
  const query = useQuery({
    queryKey: [...keys.questions(unit), asked, list.token],
    queryFn: () => examApi.questions(unit, toFilter(asked, list.term), list.cursor),
  });
  return {
    list,
    query,
    asked,
    ask: (change: Partial<Asked>) => {
      setAsked((now) => ({ ...now, ...change }));
      list.restart();
    },
    filtered:
      list.term !== "" || !!asked.kind || asked.subjectId !== subject || asked.shelf !== "all",
  };
}

export type QuestionList = ReturnType<typeof useQuestionList>;
