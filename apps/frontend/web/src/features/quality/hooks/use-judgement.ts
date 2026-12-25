import type { Evaluation, EvaluationItem, EvaluationTopic } from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { useCommand } from "~/components/forms/use-command";

import { evaluationApi, keys } from "./quality-api";

/** The level and the evidence of one item while a person writes them, and how they are saved. */
export function useJudgement(
  unit: string,
  { year }: Evaluation,
  item: EvaluationTopic,
  onSaved: () => void,
) {
  const client = useQueryClient();
  const [draft, setDraft] = useState({ level: item.level, evidence: item.evidence });
  const body = { level: draft.level, evidence: draft.evidence.trim() };
  const save = useCommand<void, EvaluationItem>({
    send: () => evaluationApi.judge(unit, year, item, body),
    done: (saved) => {
      client.setQueryData<Evaluation>(
        keys.evaluation(unit, year),
        (old) => old && merged(old, saved),
      );
      void client.invalidateQueries({ queryKey: keys.years(unit) });
      toast.success(m.evl_saved({ number: item.number }));
      onSaved();
    },
  });
  return {
    ...draft,
    changed: body.level !== item.level || body.evidence !== item.evidence,
    write: (part: Partial<typeof draft>) => {
      save.changed();
      setDraft((old) => ({ ...old, ...part }));
    },
    save,
  };
}

const merged = (old: Evaluation, saved: EvaluationItem): Evaluation => ({
  ...old,
  items: old.items.map((one) =>
    one.number === saved.number ? Object.assign({}, one, saved) : one,
  ),
});
