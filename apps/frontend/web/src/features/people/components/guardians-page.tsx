import type { GuardianSummary } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { DataList, NameCell, type DataColumn } from "@cendekia/ui/components/data-list";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { ExportList } from "~/components/data-transfer/export-list";
import { DirectoryCard } from "~/components/directory/directory-card";
import { usePrivateList } from "~/components/directory/use-private-list";
import { PageMessage } from "~/components/states/page-message";

import { guardians } from "../hooks/guardian-api";
import { guardianProblem, pinLabel, pinTone, type GuardianAccess } from "../model/guardian";
import { GuardianDetail } from "./guardian-detail";

type Props = {
  can: GuardianAccess;
  /** The guardian to show on arrival, from the search box. */
  opened?: string;
};
export function GuardiansPage({ unit, ...props }: Props & { unit: string | null }) {
  if (unit && props.can.list) return <Directory key={unit} unit={unit} {...props} />;
  return (
    <Page>
      <PageHeader title={m.family_title()} />
      <Block>
        <PageMessage>{unit ? m.family_denied() : m.family_choose()}</PageMessage>
      </Block>
    </Page>
  );
}

const columns: DataColumn[] = [
  { label: m.staff_name(), main: true },
  { label: m.family_children(), width: "w-40" },
  { label: m.family_pin(), width: "w-32 @sm:w-36", strong: true, align: "right" },
];

function Directory({ unit, can, opened }: Props & { unit: string }) {
  const list = usePrivateList();
  const [unverified, onlyUnverified] = useState(false);
  const [viewing, view] = useState(can.read ? opened : undefined);
  const [last, setLast] = useState<string>();
  const query = useQuery({
    queryKey: ["guardian-page", unit, list.token, unverified],
    queryFn: () => guardians(unit, list.term, list.cursor, unverified),
    enabled: !viewing,
    placeholderData: keepPreviousData,
    gcTime: 0,
  });
  if (viewing)
    return (
      <GuardianDetail
        unit={unit}
        id={viewing}
        can={can}
        back={() => {
          setLast(viewing);
          view(undefined);
          void query.refetch();
        }}
      />
    );
  return (
    <Page>
      <PageHeader title={m.family_title()} />
      <Block>
        <DirectoryCard
          list={list}
          query={query}
          placeholder={m.family_search()}
          explain={guardianProblem}
          filters={
            <>
              <ExportList source="people.guardians" filters={{ q: list.term }} />
              {can.change && (
                <Segmented
                  label={m.authority_filter()}
                  value={unverified ? "unverified" : "all"}
                  onChange={(next) => {
                    onlyUnverified(next === "unverified");
                    list.restart();
                  }}
                  options={[
                    { value: "all", label: m.authority_filter_all() },
                    { value: "unverified", label: m.authority_filter_pending() },
                  ]}
                />
              )}
            </>
          }
          empty={
            list.term
              ? { title: m.family_no_results() }
              : unverified
                ? { title: m.authority_all_done(), description: m.authority_all_done_note() }
                : { title: m.family_none(), description: m.family_empty_next() }
          }
        >
          {(items) => (
            <DataList
              columns={columns}
              rows={items.map((row) => ({
                key: row.id,
                cells: cells(row),
                focused: row.id === last,
                onClick: can.read ? () => view(row.id) : undefined,
              }))}
            />
          )}
        </DirectoryCard>
      </Block>
    </Page>
  );
}

const cells = (row: GuardianSummary) => [
  <NameCell key="name" name={row.fullName} />,
  m.family_child_count({ count: row.linkedStudentCount }),
  <Badge key="pin" tone={pinTone[row.pinStatus]}>
    {pinLabel[row.pinStatus]()}
  </Badge>,
];
