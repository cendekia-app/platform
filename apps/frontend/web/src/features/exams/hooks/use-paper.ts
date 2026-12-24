import { ApiError } from "@cendekia/api-client";
import type { ExamPaper, ExamPaperUpdate, ExamPick } from "@cendekia/api-client/exam";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";

import { toPicks } from "../model/paper";
import { examApi, keys } from "./exam-api";

export const usePaperQuery = (unit: string, id: string) =>
  useQuery({ queryKey: keys.paper(unit, id), queryFn: () => examApi.paper(unit, id) });

/** Everything of a paper but its questions, as it is saved. */
export const headOf = ({
  subjectId,
  grade,
  title,
  minutes,
  instructions,
  shared,
}: ExamPaper): Omit<ExamPaperUpdate, "items"> => ({
  subjectId,
  grade,
  title,
  minutes,
  instructions,
  shared,
});

/** The questions of a draft. Every change is saved at once, one after the other. */
export function usePaper(unit: string, paper: ExamPaper) {
  const client = useQueryClient();
  const replace = (next: ExamPaper) => {
    client.setQueryData(keys.paper(unit, next.id), next);
    void client.invalidateQueries({ queryKey: keys.papers(unit) });
  };
  const reload = () => void client.invalidateQueries({ queryKey: keys.paper(unit, paper.id) });
  const arrange = useMutation({
    gcTime: 0,
    mutationFn: (items: ExamPick[]) => examApi.savePaper(unit, paper, { ...headOf(paper), items }),
    onSuccess: replace,
    onError: (error) => {
      toast.error(errorMessage(error));
      if (error instanceof ApiError && (error.status === 412 || error.status === 409)) reload();
    },
  });
  const picks = toPicks(paper.items);
  return {
    replace,
    reload,
    busy: arrange.isPending,
    picks,
    arrange: (items: ExamPick[]) => arrange.mutate(items),
    add: (ids: readonly string[]) =>
      arrange.mutate([
        ...picks,
        ...ids
          .filter((id) => !picks.some(({ questionId }) => questionId === id))
          .map((questionId) => ({ questionId, points: 1 })),
      ]),
  };
}
