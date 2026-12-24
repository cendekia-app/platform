import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { PlusIcon, StarIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { affairsApi, keys } from "../hooks/affairs-api";
import { clubTime } from "../model/club";
import { ClubPage } from "./club-page";
import { ClubSheet } from "./club-sheet";

type Props = { unit: string | null; canWrite: boolean };

/** The clubs of the school, or those a teacher coaches. `ekskul` is the open one. */
export function ClubsPage({ unit, canWrite }: Props) {
  const [club, open] = useQueryState("ekskul", parseAsString.withOptions({ history: "push" }));
  if (!unit) return <PickUnit title={m.aff_clubs()} />;
  if (club)
    return <ClubPage key={club} {...{ unit, canWrite, id: club }} onBack={() => void open(null)} />;
  return <Clubs key={unit} {...{ unit, canWrite }} onOpen={(id) => void open(id)} />;
}

function Clubs({
  unit,
  canWrite,
  onOpen,
}: {
  unit: string;
  canWrite: boolean;
  onOpen: (id: string) => void;
}) {
  const client = useQueryClient();
  const [adding, add] = useState(false);
  const query = useQuery({ queryKey: keys.clubs(unit), queryFn: () => affairsApi.clubs(unit) });
  const manages = canWrite && query.data?.canManage;
  const empty = query.data?.items.length === 0;
  const button = manages && (
    <Button variant="primary" onClick={() => add(true)}>
      <PlusIcon aria-hidden />
      {m.aff_club_add()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.aff_clubs()} actions={!empty && button} />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              empty ? (
                <EmptyState
                  icon={<StarIcon />}
                  title={m.aff_clubs_empty()}
                  description={manages ? m.aff_clubs_empty_hint() : m.aff_clubs_empty_read()}
                  action={button}
                />
              ) : undefined
            }
          >
            {({ items }) => (
              <DataList
                columns={[
                  { label: m.aff_club(), main: true },
                  { label: m.aff_club_schedule(), width: "w-56", hide: "@xl" },
                  { label: m.aff_club_coach(), width: "w-44", hide: "@2xl" },
                  { label: m.aff_members(), width: "w-20", align: "right", strong: true },
                ]}
                rows={items.map((club) => ({
                  key: club.id,
                  onClick: () => onOpen(club.id),
                  cells: [
                    <span key="name" className="flex min-w-0 flex-col items-start gap-0.5">
                      {club.name}
                      <span className="font-normal text-muted-foreground @xl:hidden">
                        {clubTime(club)}
                      </span>
                      {club.archived && <Badge>{m.aff_club_archived()}</Badge>}
                    </span>,
                    clubTime(club),
                    club.coachName ?? m.tch_gone(),
                    formatNumber(club.members),
                  ],
                }))}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {adding && (
        <ClubSheet
          unit={unit}
          onSaved={({ id }) => {
            void client.invalidateQueries({ queryKey: keys.clubs(unit) });
            toast.success(m.aff_club_added());
            onOpen(id);
          }}
          onClose={() => add(false)}
        />
      )}
    </Page>
  );
}
