import type { Halaqah, Halaqahs } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { BooksIcon, PlusIcon, UsersThreeIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { keys, tahfizhApi } from "../hooks/tahfizh-api";
import { BooksDialog } from "./books-dialog";
import { CircleSheet } from "./circle-sheet";

/** Where the office makes circles: a name, a teacher, and pupils from any class (0061 FR-001). */
export function CirclesPage({ unit, canWrite }: { unit: string | null; canWrite: boolean }) {
  return unit ? (
    <Circles key={unit} unit={unit} canWrite={canWrite} />
  ) : (
    <PickUnit title={m.nav_halaqah()} />
  );
}

const columns: DataColumn[] = [
  { label: m.hlq_name(), main: true },
  { label: m.hlq_teacher(), width: "w-52", hide: "@lg" },
  { label: m.hlq_pupils(), width: "w-28", align: "right", strong: true },
];

function Circles({ unit, canWrite }: { unit: string; canWrite: boolean }) {
  const client = useQueryClient();
  const [asked, ask] = useState<"new" | "books" | Halaqah>();
  const query = useQuery({
    queryKey: keys.halaqahs(unit),
    queryFn: () => tahfizhApi.halaqahs(unit),
  });
  const circles = query.data?.halaqahs.filter(({ archived }) => !archived) ?? [];
  const add = canWrite && (
    <Button variant="primary" className="pointer-coarse:min-h-11" onClick={() => ask("new")}>
      <PlusIcon aria-hidden />
      {m.hlq_new()}
    </Button>
  );
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: ["tahfizh", unit] });
    toast.success(text);
    ask(undefined);
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_halaqah()}
        actions={
          canWrite && (
            <>
              <Button className="pointer-coarse:min-h-11" onClick={() => ask("books")}>
                <BooksIcon aria-hidden />
                {m.thf_books()}
              </Button>
              {circles.length > 0 && add}
            </>
          )
        }
      />
      <Block>
        <Card>
          <CardHeader icon={<UsersThreeIcon />} title={m.nav_halaqah()} />
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data && circles.length === 0 ? (
                <EmptyState
                  title={m.hlq_none()}
                  description={m.hlq_none_hint()}
                  action={add || undefined}
                />
              ) : undefined
            }
          >
            {() => (
              <DataList
                columns={columns}
                rows={circles.map((circle) => ({
                  key: circle.id,
                  onClick: canWrite ? () => ask(circle) : undefined,
                  cells: [
                    <span key="name" className="flex min-w-0 flex-col gap-0.5">
                      <span>{circle.name}</span>
                      <span className="text-sm font-normal text-muted-foreground @lg:hidden">
                        {circle.staffName}
                      </span>
                    </span>,
                    circle.staffName,
                    formatNumber(circle.pupils.length),
                  ],
                }))}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {asked && query.data && (
        <Asked
          {...{ unit, asked, circles }}
          data={query.data}
          onSaved={settle}
          onClose={() => ask(undefined)}
        />
      )}
    </Page>
  );
}

/** The form over the list: the reading books of the school, or a circle. */
function Asked({
  unit,
  asked,
  circles,
  data,
  onSaved,
  onClose,
}: {
  unit: string;
  asked: "new" | "books" | Halaqah;
  circles: readonly Halaqah[];
  data: Halaqahs;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  return asked === "books" ? (
    <BooksDialog
      unit={unit}
      books={data.books}
      onSaved={() => onSaved(m.thf_books_saved())}
      onClose={onClose}
    />
  ) : (
    <CircleSheet
      unit={unit}
      circle={asked === "new" ? undefined : asked}
      others={circles.filter((circle) => circle !== asked)}
      today={data.today}
      onSaved={onSaved}
      onClose={onClose}
    />
  );
}
