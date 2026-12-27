import type { Achievement } from "@cendekia/api-client/affairs";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { PlusIcon, TrophyIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { allPages } from "~/api/all-pages";
import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState, Pager } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { AskDialog } from "~/components/forms/ask-dialog";
import { PickUnit } from "~/components/states/pick-unit";

import { affairsApi, keys } from "../hooks/affairs-api";
import { usePages } from "../hooks/use-pages";
import { achievementTable, fields, levels } from "../model/achievement";
import { AchievementList } from "./achievement-list";
import { AchievementSheet } from "./achievement-sheet";

type Props = { unit: string | null; canWrite: boolean };

/** What pupils achieved, by day and never as a ranking (spec 0042 FR-006, BR-004). */
export function AchievementsPage({ unit, canWrite }: Props) {
  if (!unit) return <PickUnit title={m.nav_achievements()} />;
  return <Achievements key={unit} {...{ unit, canWrite }} />;
}

type Asking = { kind: "add" } | { kind: "read" | "edit" | "discard"; one: Achievement };

function Achievements({ unit, canWrite }: { unit: string; canWrite: boolean }) {
  const client = useQueryClient();
  const { cursor, pager } = usePages();
  const [asking, ask] = useState<Asking>();
  const query = useQuery({
    queryKey: [...keys.achievements(unit), cursor],
    queryFn: () => affairsApi.achievements(unit, cursor),
  });
  const empty = query.data?.items.length === 0;
  const close = () => ask(undefined);
  const done = (message: string) => {
    void client.invalidateQueries({ queryKey: keys.achievements(unit) });
    close();
    toast.success(message);
  };
  const reopen = () => {
    void query.refetch();
    close();
  };
  const add = canWrite && (
    <Button variant="primary" onClick={() => ask({ kind: "add" })}>
      <PlusIcon aria-hidden />
      {m.aff_ach_add()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_achievements()}
        actions={
          !empty && (
            <>
              {query.data && (
                <ExportMenu
                  subject={m.aff_ach().toLowerCase()}
                  table={async () =>
                    achievementTable(await allPages((next) => affairsApi.achievements(unit, next)))
                  }
                />
              )}
              {add}
            </>
          )
        }
      />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              empty ? (
                <EmptyState
                  icon={<TrophyIcon />}
                  title={m.aff_ach_empty()}
                  description={canWrite ? m.aff_ach_empty_hint() : undefined}
                  action={add}
                />
              ) : undefined
            }
          >
            {({ items }) => (
              <AchievementList items={items} onOpen={(one) => ask({ kind: "read", one })} />
            )}
          </ListState>
          <Pager {...pager(query.data?.nextCursor)} />
        </Card>
      </Block>
      {asking && <Forms {...{ unit, canWrite, asking, ask, done, close, reopen }} />}
    </Page>
  );
}

/** What is open on top of the list. */
function Forms({
  unit,
  canWrite,
  asking,
  ask,
  done,
  close,
  reopen,
}: {
  unit: string;
  canWrite: boolean;
  asking: Asking;
  ask: (next: Asking) => void;
  done: (message: string) => void;
  close: () => void;
  reopen: () => void;
}) {
  return (
    <>
      {asking.kind === "add" && (
        <AchievementSheet unit={unit} onSaved={() => done(m.aff_ach_added())} onClose={close} />
      )}
      {asking.kind === "read" && (
        <Reader
          one={asking.one}
          canEdit={canWrite && asking.one.canEdit}
          onAsk={(kind) => ask({ kind, one: asking.one })}
          onClose={close}
        />
      )}
      {asking.kind === "edit" && (
        <AchievementSheet
          unit={unit}
          one={asking.one}
          onSaved={() => done(m.aff_ach_saved())}
          onClose={reopen}
        />
      )}
      {asking.kind === "discard" && (
        <AskDialog
          title={m.aff_ach_discard_ask({ title: asking.one.title })}
          about={m.aff_ach_discard_about()}
          action={m.aff_discard()}
          send={() => affairsApi.discardAchievement(unit, asking.one)}
          onDone={() => done(m.aff_ach_discarded())}
          onClose={reopen}
        />
      )}
    </>
  );
}

function Reader({
  one,
  canEdit,
  onAsk,
  onClose,
}: {
  one: Achievement;
  canEdit: boolean;
  onAsk: (kind: "edit" | "discard") => void;
  onClose: () => void;
}) {
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{one.title}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-4">
          <Facts
            items={[
              ...(one.organiser ? [{ label: m.aff_ach_organiser(), value: one.organiser }] : []),
              { label: m.aff_ach_level(), value: levels[one.level]() },
              { label: m.aff_ach_field(), value: fields[one.field]() },
              { label: m.aff_date(), value: formatDate(new Date(one.achievedOn)) },
            ]}
          />
          <section>
            <h3 className="text-sm font-medium">{m.aff_pupil()}</h3>
            <ul className="divide-y text-sm">
              {one.pupils.map(({ pupil, className }) => (
                <li key={pupil.id} className="flex justify-between gap-4 py-2.5">
                  <span>{pupil.name || m.aff_gone()}</span>
                  <span className="shrink-0 text-muted-foreground">
                    {className || m.aff_no_class()}
                  </span>
                </li>
              ))}
            </ul>
          </section>
        </SheetBody>
        {canEdit && (
          <SheetFooter>
            <Button variant="ghost" onClick={() => onAsk("discard")}>
              {m.aff_discard()}
            </Button>
            <Button className="sm:ml-auto" variant="primary" onClick={() => onAsk("edit")}>
              {m.tt_edit()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}
