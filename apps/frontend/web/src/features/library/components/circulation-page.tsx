import type { LibraryBorrowerRef } from "@cendekia/api-client/library";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { SlidersHorizontalIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { PickUnit } from "~/components/states/pick-unit";

import { LendDesk } from "./lend-desk";
import { LoansList } from "./loans-list";
import { ReturnDesk } from "./return-desk";
import { RulesSheet } from "./rules-sheet";

type View = "lend" | "return" | "out";

/** The desk of the library (spec 0044): lend, take back, and see what is out. */
export function CirculationPage({ unit }: { unit: string | null }) {
  if (!unit) return <PickUnit title={m.nav_circulation()} />;
  return <Circulation key={unit} unit={unit} />;
}

function Circulation({ unit }: { unit: string }) {
  const [view, show] = useState<View>("lend");
  const [borrower, serve] = useState<LibraryBorrowerRef>();
  const [rules, setRules] = useState(false);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_circulation()}
        actions={
          <Button onClick={() => setRules(true)}>
            <SlidersHorizontalIcon aria-hidden />
            {m.lib_rules()}
          </Button>
        }
      />
      <Segmented<View>
        className="self-start"
        label={m.nav_circulation()}
        value={view}
        onChange={(next) => {
          serve(undefined);
          show(next);
        }}
        options={[
          { value: "lend", label: m.lib_lend() },
          { value: "return", label: m.lib_return() },
          { value: "out", label: m.lib_out() },
        ]}
      />
      {view === "lend" && <LendDesk {...{ unit, borrower }} />}
      {view === "return" && <ReturnDesk unit={unit} />}
      {view === "out" && (
        <LoansList
          unit={unit}
          onOpen={({ reader: { kind, id } }) => {
            serve({ kind, id });
            show("lend");
          }}
        />
      )}
      {rules && <RulesSheet unit={unit} onClose={() => setRules(false)} />}
    </Page>
  );
}
