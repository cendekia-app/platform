import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ArrowUpTrayIcon } from "@heroicons/react/20/solid";
import { BuildingLibraryIcon } from "@heroicons/react/24/outline";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { CrudPage, RULES, type CrudConfig, type CrudField } from "~/components/common/crud-page";
import {
  applyRules,
  type FilterField,
  type FilterRule,
} from "~/components/data-grid/data-grid-model";
import { FilterBuilder } from "~/components/data-grid/filter-builder";

import { demoUnits } from "../hooks/demo-units";
import type { Profile, UnitRepository } from "../model/unit-repository";

type Props = { workspace?: Parameters<typeof demoUnits>[0]; unit: string | null; canAct: boolean };

export function UnitsPage(props: Props) {
  if (import.meta.env.VITE_API_MOCK === "true") return <DemoDirectory {...props} />;
  return (
    <Page>
      <PageHeader title={m.institution_units_title()} />
      <Block>
        <Card className="p-5">{m.institution_units_live()}</Card>
      </Block>
    </Page>
  );
}

function DemoDirectory({ unit, canAct, workspace: data }: Props) {
  return data ? (
    <Directory
      key={JSON.stringify(data.units.map((u) => u.id))}
      repository={demoUnits(data, unit)}
      canAct={canAct}
      canAdd={data.acrossUnits}
    />
  ) : null;
}

const FILTER_FIELDS: FilterField[] = [
  {
    id: "source",
    label: "Sumber data",
    kind: "option",
    options: [
      { value: "Dapodik", label: "Dapodik" },
      { value: "EMIS", label: "EMIS" },
    ],
  },
  {
    id: "accreditation",
    label: "Akreditasi",
    kind: "option",
    options: [
      { value: "A", label: "A" },
      { value: "B", label: "B" },
      { value: "C", label: "C" },
      { value: "Belum", label: "Belum" },
    ],
  },
];

function buildProfileFields(): CrudField<Profile>[] {
  return [
    { key: "name", label: m.institution_units_name(), group: "Identitas", required: true },
    {
      key: "npsn",
      label: "NPSN",
      group: "Identitas",
      validate: RULES.digits(8, "NPSN"),
      column: { width: "w-28" },
    },
    {
      key: "nsm",
      label: "NSM",
      group: "Identitas",
      hint: "Untuk madrasah, dari EMIS",
      validate: RULES.digits(12, "NSM"),
      column: { width: "w-36", hidden: true },
    },
    {
      key: "status",
      label: m.institution_units_status(),
      group: "Identitas",
      kind: "option",
      options: [m.institution_units_private(), m.institution_units_public()],
      column: { width: "w-24", hidden: true },
    },
    {
      key: "source",
      label: m.institution_units_source(),
      group: "Identitas",
      kind: "option",
      options: ["Dapodik", "EMIS"],
      hint: "Madrasah mendata ke EMIS Kemenag",
      column: { width: "w-28" },
      display: (r) => <Badge tone={r.source === "EMIS" ? "info" : "neutral"}>{r.source}</Badge>,
    },
    {
      key: "principal",
      label: m.institution_units_principal(),
      group: "Identitas",
      column: { width: "w-48" },
    },
    {
      key: "accreditation",
      label: m.institution_units_accreditation(),
      group: "Legalitas",
      kind: "option",
      options: ["A", "B", "C", m.institution_units_none()],
      column: { width: "w-24" },
    },
    {
      key: "until",
      label: m.institution_units_until(),
      group: "Legalitas",
      kind: "date",
      column: { width: "w-32", hidden: true },
    },
    { key: "permit", label: m.institution_units_permit(), group: "Legalitas" },
    {
      key: "founded",
      label: m.institution_units_founded(),
      group: "Legalitas",
      validate: RULES.digits(4, "Tahun"),
    },
    { key: "address", label: m.institution_units_address(), group: "Lokasi" },
    { key: "village", label: m.institution_units_village(), group: "Lokasi" },
    { key: "district", label: m.institution_units_district(), group: "Lokasi" },
    {
      key: "lat",
      label: m.institution_units_lat(),
      group: "Lokasi",
      hint: "Untuk zonasi SPMB dan peta murid",
    },
    { key: "lng", label: m.institution_units_lng(), group: "Lokasi" },
    {
      key: "schedule",
      label: m.institution_units_schedule(),
      group: "Data periodik",
      kind: "option",
      options: [
        m.institution_units_morning(),
        m.institution_units_afternoon(),
        m.institution_units_both(),
        m.institution_units_full(),
      ],
    },
    { key: "curriculum", label: m.institution_units_curriculum(), group: "Data periodik" },
    { key: "electricity", label: m.institution_units_electricity(), group: "Data periodik" },
    { key: "internet", label: m.institution_units_internet(), group: "Data periodik" },
    {
      key: "water",
      label: m.institution_units_water(),
      group: "Data periodik",
      kind: "option",
      options: [
        m.institution_units_enough(),
        m.institution_units_low(),
        m.institution_units_absent(),
      ],
    },
  ];
}

export function Directory({
  repository: initial,
  canAct,
  canAdd,
}: {
  repository: UnitRepository;
  canAct: boolean;
  canAdd: boolean;
}) {
  const [repository] = useState(initial);
  const [rows, setRows] = useState<Profile[]>(() => repository.list());
  const [rules, setRules] = useState<FilterRule[]>([]);

  const filteredRows = useMemo(
    () =>
      applyRules(rows, rules, FILTER_FIELDS, (row, id) => {
        if (id === "source") return row.source;
        if (id === "accreditation") return row.accreditation;
        return "";
      }),
    [rows, rules],
  );

  const fields = useMemo(() => buildProfileFields(), []);
  const icon = useMemo(() => <BuildingLibraryIcon />, []);
  const filterControl = useMemo(
    () => <FilterBuilder fields={FILTER_FIELDS} rules={rules} onChange={setRules} />,
    [rules],
  );
  const importAction = useMemo(
    () =>
      canAct && canAdd ? (
        <Button
          variant="secondary"
          onClick={() =>
            toast("Impor lembaga siap dipakai setelah sinkronisasi Dapodik/EMIS aktif.")
          }
        >
          <ArrowUpTrayIcon />
          Impor
        </Button>
      ) : null,
    [canAct, canAdd],
  );

  const config = useMemo<CrudConfig<Profile>>(
    () => ({
      title: m.institution_units_title(),
      noun: "lembaga",
      icon,
      fields,
      blank: () => {
        const { id: _ignored, ...rest } = repository.blank();
        return rest;
      },
      name: (r) => r.name,
      sub: (r) => `NPSN ${r.npsn || "belum ada"}`,
      keeps: () => "Lembaga ini punya murid, pegawai dan transaksi.",
      consequence: "Lembaga dihapus dari daftar.",
      actions: importAction,
      filters: filterControl,
      store: {
        key: "institution-units",
        rows: filteredRows,
        onCreate: (item) => {
          const nextRows = repository.save({ ...repository.blank(), ...item, id: "" });
          setRows(nextRows);
          return nextRows[0] ?? { ...repository.blank(), ...item, id: "demo-new" };
        },
        onUpdate: (id, patch) => {
          const current = rows.find((r) => r.id === id);
          if (!current) return;
          setRows(repository.save({ ...current, ...patch }));
        },
        onArchive: (id, archived) => {
          const current = rows.find((r) => r.id === id);
          if (!current) return;
          setRows(repository.save({ ...current, archived }));
        },
        onRemove: (ids) => {
          const removed: Profile[] = [];
          for (const id of ids) {
            const current = rows.find((r) => r.id === id);
            if (current) {
              removed.push(current);
              setRows(repository.save({ ...current, archived: true }));
            }
          }
          return removed;
        },
      },
    }),
    [icon, fields, repository, importAction, filterControl, filteredRows, rows],
  );

  return <CrudPage config={config} readOnly={!canAct} />;
}
