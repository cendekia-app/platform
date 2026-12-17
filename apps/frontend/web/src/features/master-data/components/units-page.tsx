import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useMemo, useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";

import { demoUnits } from "../hooks/demo-units";
import type { Profile, UnitRepository } from "../model/unit-repository";
import { labels, ProfileSheet } from "./profile-sheet";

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
      canAdd={unit === null && data.acrossUnits}
    />
  ) : null;
}

const columns = ["npsn", "nsm", "status", "source", "principal", "accreditation", "until"] as const;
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
  const [rows, setRows] = useState(() => repository.list());
  const [selected, setSelected] = useState<Profile | null>(null);
  const [query, setQuery] = useState("");
  const [scope, setScope] = useState<"active" | "archive">("active");
  const [more, setMore] = useState(false);
  const active = rows.filter((r) => !r.archived).length;
  const visible = columns.filter((key) => more || !["nsm", "status", "until"].includes(key));
  const results = rows.filter(
    (row) =>
      row.archived === (scope === "archive") &&
      [row.name, ...columns.map((k) => row[k])]
        .join(" ")
        .toLowerCase()
        .includes(query.trim().toLowerCase()),
  );
  const save = (profile: Profile) => {
    setRows(repository.save(profile));
    setSelected(null);
    if (!profile.id) {
      setQuery("");
      setScope("active");
    }
  };
  const layout = more
    ? "@5xl:grid-cols-[2fr_repeat(7,minmax(0,1fr))]"
    : "@5xl:grid-cols-[2fr_1fr_1fr_1fr_1fr]";
  const addAction = useMemo(
    () =>
      canAct && canAdd ? (
        <Button variant="primary" onClick={() => setSelected(repository.blank())}>
          <PlusIcon />
          {m.institution_units_add()}
        </Button>
      ) : null,
    [canAct, canAdd, repository],
  );
  const scopeFilters = useMemo(
    () => (
      <Segmented
        className="flex-wrap"
        label={m.institution_units_status()}
        value={scope}
        onChange={setScope}
        options={[
          { value: "active", label: m.institution_units_active(), count: active },
          {
            value: "archive",
            label: m.institution_units_archive(),
            count: rows.length - active,
          },
        ]}
      />
    ),
    [scope, active, rows.length],
  );
  const columnsToggle = useMemo(
    () => (
      <Button aria-pressed={more} onClick={() => setMore((prev) => !prev)}>
        {m.institution_units_columns()}
      </Button>
    ),
    [more],
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.institution_units_title()}
        meta={[m.institution_units_demo()]}
        actions={addAction}
      />
      <Block>
        <Card className="@container">
          <Toolbar
            inset
            search={query}
            onSearch={setQuery}
            placeholder={m.institution_units_search()}
            filters={scopeFilters}
            actions={columnsToggle}
          />
          <DirectoryRows
            layout={layout}
            visible={visible}
            results={results}
            onSelect={setSelected}
          />
        </Card>
      </Block>
      {selected && (
        <ProfileSheet
          row={selected}
          save={canAct ? save : undefined}
          close={() => setSelected(null)}
        />
      )}
    </Page>
  );
}

function DirectoryRows({
  layout,
  visible,
  results,
  onSelect,
}: {
  layout: string;
  visible: (typeof columns)[number][];
  results: Profile[];
  onSelect: (row: Profile) => void;
}) {
  return (
    <>
      <div
        className={
          "hidden gap-3 border-b px-5 py-2 text-xs text-muted-foreground @5xl:grid " + layout
        }
      >
        <span>{labels.name()}</span>
        {visible.map((k) => (
          <span key={k}>{labels[k]()}</span>
        ))}
      </div>
      {results.map((row) => (
        <button
          key={row.id}
          className={
            "grid w-full items-center gap-2 border-b px-5 py-4 text-start text-sm last:border-0 hover:bg-subtle focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset @5xl:gap-3 " +
            layout
          }
          onClick={() => onSelect(row)}
        >
          <span className="font-semibold">{row.name}</span>
          {visible.map((k) => (
            <span className="flex flex-wrap justify-between gap-1" key={k}>
              <span className="text-muted-foreground @5xl:hidden">{labels[k]()}</span>
              {k === "source" ? (
                <Badge tone={row.source === "EMIS" ? "info" : "neutral"}>{row.source}</Badge>
              ) : (
                row[k] || "—"
              )}
            </span>
          ))}
        </button>
      ))}
      {!results.length && <output className="block p-5">{m.institution_units_empty()}</output>}
    </>
  );
}
