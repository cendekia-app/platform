import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { usePrivateList } from "~/components/directory/use-private-list";

import { keys, learningApi } from "./learning-api";

export type Shelf = "all" | "mine" | "archived";

/** One page of lesson plans with its search and filters. */
export function usePlanList(unit: string, subject?: string) {
  const list = usePrivateList();
  const [asked, setAsked] = useState<{ subjectId: string | undefined; shelf: Shelf }>({
    subjectId: subject,
    shelf: "all",
  });
  const { subjectId, shelf } = asked;
  const query = useQuery({
    queryKey: [...keys.plans(unit), asked, list.token],
    queryFn: () =>
      learningApi.plans(
        unit,
        {
          ...(subjectId ? { subjectId } : {}),
          ...(list.term ? { q: list.term } : {}),
          ...(shelf === "mine" ? { mine: true } : {}),
          ...(shelf === "archived" ? { archived: true } : {}),
        },
        list.cursor,
      ),
  });
  return {
    list,
    query,
    asked,
    ask: (change: Partial<typeof asked>) => {
      setAsked((now) => ({ ...now, ...change }));
      list.restart();
    },
    filtered: list.term !== "" || subjectId !== subject || shelf !== "all",
  };
}

export type PlanList = ReturnType<typeof usePlanList>;
