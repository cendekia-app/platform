import type { Evaluation, Improvement } from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { PlusIcon, WrenchIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { keys } from "../hooks/quality-api";
import { improvementState } from "../model/evaluation";
import { ImprovementDialog } from "./improvement-dialog";

/** What the school will do: for one item with a button to add, or for the whole year. */
export function ImprovementsCard({
  unit,
  evaluation,
  today,
  canEdit,
  item,
}: {
  unit: string;
  evaluation: Evaluation;
  today: string;
  canEdit: boolean;
  item?: number;
}) {
  const client = useQueryClient();
  const [editing, edit] = useState<Improvement | "new">();
  const all = evaluation.improvements;
  const shown = item === undefined ? all : all.filter((one) => one.item === item);
  return (
    <Card>
      <CardHeader
        title={m.fix_title()}
        icon={<WrenchIcon aria-hidden />}
        actions={
          canEdit &&
          item !== undefined && (
            <Button onClick={() => edit("new")}>
              <PlusIcon aria-hidden />
              {m.fix_add()}
            </Button>
          )
        }
      />
      {shown.length === 0 &&
        (item === undefined ? (
          <EmptyState
            icon={<WrenchIcon aria-hidden />}
            title={m.fix_none()}
            description={m.fix_none_hint()}
          />
        ) : (
          <p className="px-5 pt-1 pb-5 text-sm text-muted-foreground">{m.fix_none_here()}</p>
        ))}
      <ul className="divide-y" aria-label={m.fix_title()}>
        {shown.map((one) => (
          <li key={one.id}>
            <Line
              {...{ one, today }}
              named={item === undefined}
              onEdit={canEdit ? () => edit(one) : undefined}
            />
          </li>
        ))}
      </ul>
      {editing && (
        <ImprovementDialog
          {...{ unit, today }}
          year={evaluation.year}
          item={item ?? (editing === "new" ? 1 : editing.item)}
          one={editing === "new" ? undefined : editing}
          onSaved={() => {
            void client.invalidateQueries({ queryKey: keys.evaluation(unit, evaluation.year) });
            void client.invalidateQueries({ queryKey: keys.years(unit) });
            edit(undefined);
            toast.success(m.fix_saved());
          }}
          onClose={() => edit(undefined)}
        />
      )}
    </Card>
  );
}

function Line({
  one,
  today,
  named,
  onEdit,
}: {
  one: Improvement;
  today: string;
  /** Says which item it belongs to. */
  named: boolean;
  onEdit?: () => void;
}) {
  const { tone, text, by } = improvementState(one, today);
  const Tag = onEdit ? "button" : "div";
  return (
    <Tag
      {...(onEdit && { type: "button" as const, onClick: onEdit })}
      className="flex min-h-14 w-full items-start gap-3 px-5 py-3.5 text-left text-sm outline-none [button&]:hover:bg-subtle [button&]:focus-visible:shadow-focus"
    >
      <span className="min-w-0 flex-1">
        {named && (
          <span className="block text-xs text-muted-foreground">
            {m.evl_item({ number: one.item })}
          </span>
        )}
        <span className="block font-medium">{one.plan}</span>
        <span className="block text-muted-foreground">{by}</span>
        {one.doneNote && <span className="mt-1 block">{one.doneNote}</span>}
      </span>
      <Badge tone={tone}>{text}</Badge>
    </Tag>
  );
}
