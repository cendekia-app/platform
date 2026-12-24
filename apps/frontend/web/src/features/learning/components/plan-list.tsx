import type { Subject } from "@cendekia/api-client/academic";
import type { LessonPlan } from "@cendekia/api-client/learning";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DataList } from "@cendekia/ui/components/data-list";
import { Select } from "@cendekia/ui/components/select";

import { errorMessage } from "~/api/errors";
import { DirectoryCard } from "~/components/directory/directory-card";

import { usePlanList, type Shelf } from "../hooks/use-plan-list";
import { PlanState } from "./plan-state";

const any = "any";

/** Lesson plans to search and open. With a fixed subject it is the list to choose from for a lesson. */
export function PlanList({
  unit,
  subjectId,
  subjects,
  writes,
  onOpen,
}: {
  unit: string;
  subjectId?: string;
  subjects: readonly Subject[];
  writes: boolean;
  onOpen: (plan: LessonPlan) => void;
}) {
  const { list, query, asked, ask, filtered } = usePlanList(unit, subjectId);
  const subjectName = (id: string) => subjects.find((subject) => subject.id === id)?.name ?? "";
  return (
    <DirectoryCard
      list={list}
      query={query}
      placeholder={m.lrn_search()}
      explain={errorMessage}
      filters={
        <>
          {!subjectId && (
            <Select
              aria-label={m.exm_subject()}
              className="w-44"
              value={asked.subjectId ?? any}
              onValueChange={(value) => ask({ subjectId: value === any ? undefined : value })}
              options={[
                { value: any, label: m.exm_any_subject() },
                ...subjects.map(({ id, name }) => ({ value: id, label: name })),
              ]}
            />
          )}
          <Select
            aria-label={m.exm_shelf()}
            className="w-40"
            value={asked.shelf}
            onValueChange={(value) => ask({ shelf: value as Shelf })}
            options={[
              { value: "all", label: m.lrn_shelf_all() },
              { value: "mine", label: m.lrn_shelf_mine() },
              { value: "archived", label: m.exm_shelf_archived() },
            ]}
          />
        </>
      }
      empty={
        filtered
          ? { title: m.lrn_no_match() }
          : {
              title: m.lrn_plans_empty(),
              description: writes ? m.lrn_plans_empty_hint() : m.lrn_plans_empty_read(),
            }
      }
    >
      {(items) => (
        <DataList
          columns={[
            { label: m.lrn_title(), main: true },
            { label: m.exm_subject(), width: "w-36", hide: "@xl" },
            { label: m.exm_grade(), width: "w-20", hide: "@xl" },
            { label: m.lrn_meetings(), width: "w-24", align: "right", hide: "@2xl" },
            { label: m.exm_author(), width: "w-40", hide: "@2xl" },
            { label: m.exm_status(), width: "w-32" },
          ]}
          rows={items.map((plan) => ({
            key: plan.id,
            onClick: () => onOpen(plan),
            cells: [
              <span key="title" className="line-clamp-2">
                {plan.title}
              </span>,
              subjectName(plan.subjectId),
              plan.grade,
              formatNumber(plan.meetings),
              plan.mine
                ? plan.shared
                  ? m.exm_mine_shared()
                  : m.exm_mine()
                : (plan.authorName ?? ""),
              <PlanState key="state" complete={plan.complete} />,
            ],
          }))}
        />
      )}
    </DirectoryCard>
  );
}
