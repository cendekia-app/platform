import type { Rubric } from "@cendekia/api-client/grading";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { ListChecksIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { rubricKeys, rubricsQuery } from "~/api/rubrics";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { RubricForm } from "./rubric-form";
import { RubricSheet } from "./rubric-sheet";

type Open = { view: Rubric } | { edit: Rubric } | { copy?: Rubric };

/** The rubrics of the school (spec 0096). Teachers write them once and put them on their work. */
export function RubricsPage({ unit, canWrite }: { unit: string | null; canWrite: boolean }) {
  if (!unit) return <PickUnit title={m.nav_rubrics()} />;
  return <Library key={unit} unit={unit} canWrite={canWrite} />;
}

function Library({ unit, canWrite }: { unit: string; canWrite: boolean }) {
  const client = useQueryClient();
  const query = useQuery(rubricsQuery(unit));
  const [term, search] = useState("");
  const [open, show] = useState<Open>();
  const close = () => show(undefined);
  const saved = (text: string) => () => {
    void client.invalidateQueries({ queryKey: rubricKeys(unit) });
    close();
    toast.success(text);
  };
  const add = canWrite && (
    <Button variant="primary" onClick={() => show({})}>
      <PlusIcon aria-hidden />
      {m.rub_add()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_rubrics()}
        actions={add && <span className="contents max-sm:hidden">{add}</span>}
      />
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage}>
            {(rubrics) => {
              if (rubrics.length === 0)
                return (
                  <EmptyState
                    icon={<ListChecksIcon />}
                    title={m.rub_empty()}
                    description={canWrite ? m.rub_empty_hint() : undefined}
                    action={add}
                  />
                );
              const wanted = term.trim().toLowerCase();
              const found = rubrics.filter((r) => r.title.toLowerCase().includes(wanted));
              return (
                <>
                  <Toolbar inset search={term} onSearch={search} placeholder={m.rub_search()} />
                  <DataList
                    columns={[
                      { label: m.rub_title(), main: true },
                      { label: m.rub_author(), width: "w-40", hide: "@xl" },
                      { label: m.rub_criteria(), width: "w-20", align: "right", hide: "@md" },
                      { label: m.rub_most(), width: "w-28", align: "right", strong: true },
                    ]}
                    rows={found.map((r) => ({
                      key: r.id,
                      onClick: () => show({ view: r }),
                      cells: [
                        <span key="title" className="flex flex-wrap items-center gap-2">
                          {r.title}
                          {r.retired && <Badge>{m.rub_retired()}</Badge>}
                        </span>,
                        r.authorName ?? "–",
                        formatNumber(r.criteria.length),
                        formatNumber(r.most),
                      ],
                    }))}
                    empty={<EmptyState title={m.rub_no_match()} />}
                  />
                </>
              );
            }}
          </ListState>
        </Card>
      </Block>
      {add && !!query.data?.length && <ActionDock>{add}</ActionDock>}
      {open && "view" in open && (
        <RubricSheet
          unit={unit}
          rubric={open.view}
          canWrite={canWrite}
          onEdit={() => show({ edit: open.view })}
          onCopy={() => show({ copy: open.view })}
          onDone={saved}
          onClose={close}
        />
      )}
      {open && !("view" in open) && (
        <RubricForm
          unit={unit}
          rubric={"edit" in open ? open.edit : undefined}
          from={"copy" in open ? open.copy : undefined}
          onSaved={saved(m.rub_saved())}
          onClose={close}
        />
      )}
    </Page>
  );
}
