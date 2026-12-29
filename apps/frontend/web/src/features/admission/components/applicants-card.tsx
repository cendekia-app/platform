import type { ApplicationRow, Intake } from "@cendekia/api-client/admission";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { DataList, NameCell, type DataColumn } from "@cendekia/ui/components/data-list";
import { Select } from "@cendekia/ui/components/select";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { DirectoryCard } from "~/components/directory/directory-card";
import { usePrivateList } from "~/components/directory/use-private-list";

import { admissionApi, keys } from "../hooks/admission-api";
import { filterOptions, stateOf, type Filter } from "../model/intake";

/** The families of a wave by registration number. A name never reaches the address or a query key. */
export function ApplicantsCard({
  unit,
  wave,
  onOpen,
}: {
  unit: string;
  wave: Intake;
  onOpen: (id: string) => void;
}) {
  const list = usePrivateList();
  const [filter, setFilter] = useState<Filter>("all");
  const query = useQuery({
    queryKey: [...keys.inside(unit, wave.id), "applications", filter, list.token],
    queryFn: () =>
      admissionApi.applications(unit, wave.id, {
        filter,
        term: list.term,
        ...(list.cursor ? { cursor: list.cursor } : {}),
      }),
    placeholderData: keepPreviousData,
    gcTime: 0,
  });
  const scored = wave.order === "score";
  const columns: DataColumn[] = [
    { label: m.adm_child(), main: true },
    { label: m.pupil_birthday(), width: "w-36", hide: "@2xl" },
    ...(wave.documents.length
      ? [{ label: m.adm_papers(), width: "w-24", hide: "@xl" as const }]
      : []),
    ...(scored ? [{ label: m.adm_score(), width: "w-20", hide: "@xl" as const }] : []),
    { label: m.withdrawal_col_status(), width: "w-36", strong: true },
  ];
  const cells = (row: ApplicationRow) => {
    const state = stateOf(row);
    return [
      <NameCell
        key="name"
        name={row.erased ? m.adm_erased() : row.name}
        tags={[
          m.adm_number({ number: row.number }),
          ...(row.unfinished ? [m.adm_reregister_open({ count: row.unfinished })] : []),
        ]}
      />,
      row.birthDate ? formatDate(row.birthDate) : "-",
      ...(wave.documents.length
        ? [m.adm_papers_of({ seen: row.documentsSeen, total: wave.documents.length })]
        : []),
      ...(scored ? [row.score === undefined ? "-" : formatNumber(row.score)] : []),
      <Badge key="state" tone={state.tone}>
        {state.text}
      </Badge>,
    ];
  };
  const narrowed = !!list.term || filter !== "all";
  return (
    <DirectoryCard
      list={list}
      query={query}
      placeholder={m.adm_search()}
      explain={errorMessage}
      filters={
        <Select
          aria-label={m.adm_filter()}
          className="w-52"
          value={filter}
          options={filterOptions(wave)}
          onValueChange={(value) => {
            setFilter(value as Filter);
            list.restart();
          }}
        />
      }
      empty={
        narrowed
          ? { title: m.adm_no_match() }
          : { title: m.adm_no_applicants(), description: m.adm_no_applicants_hint() }
      }
    >
      {(rows) => (
        <DataList
          columns={columns}
          rows={rows.map((row) => ({
            key: row.id,
            cells: cells(row),
            onClick: () => onOpen(row.id),
          }))}
        />
      )}
    </DirectoryCard>
  );
}
