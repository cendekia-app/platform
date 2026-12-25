import type { Evaluation } from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsInteger, useQueryStates } from "nuqs";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import { AskDialog } from "~/components/forms/ask-dialog";
import { PickUnit } from "~/components/states/pick-unit";

import { evaluationApi, keys } from "../hooks/quality-api";
import type { EvaluationAccess } from "../model/access";
import { evaluationTable, evaluationYears, judged, writable } from "../model/evaluation";
import { ImprovementsCard } from "./improvements-card";
import { ItemPage } from "./item-page";
import { ProgressCard } from "./progress-card";
import { TopicCard } from "./topic-card";

type Props = { unit: string; can: EvaluationAccess };

/** The school judges itself on the accreditation items, one at a time (spec 0056, FR-010 to FR-013). */
export function EvaluationPage({ unit, can }: { unit: string | null; can: EvaluationAccess }) {
  if (!unit) return <PickUnit title={m.nav_self_evaluation()} />;
  return <Years key={unit} {...{ unit, can }} />;
}

function Years({ unit, can }: Props) {
  const [at, go] = useQueryStates({ tahun: parseAsInteger, butir: parseAsInteger });
  const years = useQuery({ queryKey: keys.years(unit), queryFn: () => evaluationApi.years(unit) });
  const today = years.data?.today ?? "";
  const known = today
    ? evaluationYears(
        today,
        (years.data?.items ?? []).map(({ year }) => year),
      )
    : [];
  const year = at.tahun && known.includes(at.tahun) ? at.tahun : known[0];
  const query = useQuery({
    queryKey: keys.evaluation(unit, year ?? 0),
    queryFn: () => evaluationApi.one(unit, year ?? 0),
    enabled: year !== undefined,
  });
  const picker = year !== undefined && (
    <Select
      aria-label={m.evl_year()}
      className="@3xl:w-28"
      value={String(year)}
      onValueChange={(value) => void go({ tahun: Number(value), butir: null })}
      options={known.map((value) => ({ value: String(value), label: String(value) }))}
    />
  );
  if (!query.data)
    return (
      <Page>
        <PageHeader title={m.nav_self_evaluation()} actions={picker} />
        <ListState query={years.isError ? years : query} explain={errorMessage}>
          {() => null}
        </ListState>
      </Page>
    );
  const evaluation = query.data;
  const edits = { ...can, edit: can.edit && writable(evaluation.year, today) };
  const item = evaluation.items.find(({ number }) => number === at.butir);
  const open = (number: number | null) => void go({ tahun: evaluation.year, butir: number });
  if (item)
    return (
      <ItemPage key={item.number} {...{ unit, evaluation, item, today }} can={edits} onGo={open} />
    );
  return <Overview {...{ unit, evaluation, today, picker }} can={edits} onOpen={open} />;
}

function Overview({
  unit,
  can,
  evaluation,
  today,
  picker,
  onOpen,
}: Props & {
  evaluation: Evaluation;
  today: string;
  picker: ReactNode;
  onOpen: (number: number) => void;
}) {
  const client = useQueryClient();
  const [asking, ask] = useState<"finish" | "reopen">();
  const { items, improvements, year, finishedOn, version } = evaluation;
  const settled = (message: string) => (saved: Evaluation) => {
    client.setQueryData(keys.evaluation(unit, year), saved);
    void client.invalidateQueries({ queryKey: keys.years(unit) });
    ask(undefined);
    toast.success(message);
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_self_evaluation()}
        actions={
          <>
            {picker}
            {judged(items) > 0 && (
              <ExportMenu
                subject={m.evl_export({ year })}
                table={() => evaluationTable(evaluation, today)}
              />
            )}
            {finishedOn && can.finish && writable(year, today) && (
              <Button onClick={() => ask("reopen")}>{m.evl_reopen()}</Button>
            )}
          </>
        }
      />
      <Block>
        <ProgressCard {...{ evaluation, can, onOpen }} onFinish={() => ask("finish")} />
      </Block>
      <TopicCard {...{ items, improvements, onOpen }} />
      <Block>
        <ImprovementsCard {...{ unit, evaluation, today }} canEdit={can.edit} />
      </Block>
      {asking === "finish" && (
        <AskDialog
          title={m.evl_finish_ask({ year })}
          about={m.evl_finish_about()}
          action={m.evl_finish()}
          send={() => evaluationApi.finish(unit, year, version)}
          onDone={settled(m.evl_finished())}
          onClose={() => ask(undefined)}
        />
      )}
      {asking === "reopen" && (
        <AskDialog
          title={m.evl_reopen_ask({ year })}
          about={m.evl_reopen_about()}
          action={m.evl_reopen()}
          send={() => evaluationApi.reopen(unit, year, version)}
          onDone={settled(m.evl_reopened())}
          onClose={() => ask(undefined)}
        />
      )}
    </Page>
  );
}
