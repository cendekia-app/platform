import type { Evaluation, EvaluationItemForm, EvaluationTopic } from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter } from "@cendekia/ui/components/card";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Progress } from "@cendekia/ui/components/progress";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { LeaveGuard } from "~/components/flow/leave-guard";
import { Failure } from "~/components/forms/form-sheet";
import { BackTitle } from "~/components/page/back-title";

import { useJudgement } from "../hooks/use-judgement";
import type { EvaluationAccess } from "../model/access";
import { levelName, levels, levelTone } from "../model/evaluation";
import { ImprovementsCard } from "./improvements-card";

/** One item on its own page, so that it fits a phone and can be left and resumed (UX-001). */
export function ItemPage({
  unit,
  evaluation,
  item,
  today,
  can,
  onGo,
}: {
  unit: string;
  evaluation: Evaluation;
  item: EvaluationTopic;
  today: string;
  can: EvaluationAccess;
  /** Opens another item, or the list with null. */
  onGo: (number: number | null) => void;
}) {
  const { items, finishedOn } = evaluation;
  const [leaving, leave] = useState<number | null>();
  const open = can.edit && !finishedOn;
  const last = item.number === items.length;
  const forward = last ? null : item.number + 1;
  const { level, evidence, write, save, ...draft } = useJudgement(unit, evaluation, item, () =>
    onGo(forward),
  );
  const changed = open && draft.changed;
  const go = (to: number | null) => (changed ? leave(to) : onGo(to));
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.evl_back()} onBack={() => go(null)}>
            {m.evl_item_of({ number: item.number, total: items.length })}
          </BackTitle>
        }
      />
      <Block>
        <Card className="mx-auto w-full max-w-3xl">
          <Progress
            className="rounded-none"
            size="sm"
            value={item.number}
            max={items.length}
            aria-label={m.evl_item_of({ number: item.number, total: items.length })}
          />
          <div className="flex flex-col gap-6 p-5 sm:p-6">
            <div>
              <p className="mb-1 text-sm text-muted-foreground">{item.component}</p>
              <p className="text-md font-medium text-balance">{item.text}</p>
            </div>
            {open ? (
              <JudgementFields {...{ level, evidence }} onWrite={write} />
            ) : (
              <div className="flex flex-col items-start gap-3 text-sm">
                <Badge tone={levelTone(item.level)}>{levelName(item.level)}</Badge>
                <p className={item.evidence ? "whitespace-pre-line" : "text-muted-foreground"}>
                  {item.evidence || m.evl_evidence_none()}
                </p>
              </div>
            )}
            <Failure text={save.failure} />
          </div>
          <CardFooter className="justify-between">
            <Button
              variant="ghost"
              disabled={item.number === 1 || save.busy}
              onClick={() => go(item.number - 1)}
            >
              {m.evl_previous()}
            </Button>
            {changed ? (
              <Button variant="primary" loading={save.busy} onClick={() => save.run()}>
                {last ? m.evl_save() : m.evl_save_next()}
              </Button>
            ) : (
              <Button disabled={last} onClick={() => go(forward)}>
                {m.evl_next()}
              </Button>
            )}
          </CardFooter>
        </Card>
      </Block>
      <Block>
        <div className="mx-auto w-full max-w-3xl">
          <ImprovementsCard
            {...{ unit, evaluation, today }}
            canEdit={can.edit}
            item={item.number}
          />
        </div>
      </Block>
      <LeaveGuard
        active={changed}
        moved={leaving !== undefined}
        onStay={() => leave(undefined)}
        onLeave={() => leaving !== undefined && onGo(leaving)}
        title={m.evl_leave()}
        hint={m.evl_leave_hint()}
      />
    </Page>
  );
}

function JudgementFields({
  level,
  evidence,
  onWrite,
}: EvaluationItemForm & { onWrite: (part: Partial<EvaluationItemForm>) => void }) {
  return (
    <>
      <Field label={m.evl_level()}>
        <ChoiceGroup
          className="grid grid-cols-2 gap-2 @2xl:grid-cols-4"
          value={level ? String(level) : ""}
          onValueChange={(value) => onWrite({ level: Number(value) })}
        >
          {levels.map((value) => (
            <ChoiceItem key={value} value={String(value)}>
              {levelName(value)}
            </ChoiceItem>
          ))}
        </ChoiceGroup>
      </Field>
      <Field label={m.evl_evidence()}>
        <Textarea
          maxLength={2000}
          placeholder={m.evl_evidence_example()}
          value={evidence}
          onChange={(event) => onWrite({ evidence: event.target.value })}
        />
      </Field>
    </>
  );
}
