import { listInstitutions, type Institution, type UnitSummary } from "@cendekia/api-client/org";
import { m } from "@cendekia/i18n/messages";
import { OrgAvatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import { Block } from "@cendekia/ui/components/page";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { RecordList } from "~/components/record-list";
import { consoleError, everyPage, ok, readOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { levels } from "~/lib/levels";

import { InstitutionForm } from "./name-form";
import { UnitForm } from "./unit-form";
import { UnitSheet } from "./unit-sheet";

type Step =
  | { kind: "institution"; institution?: Institution }
  | { kind: "unit"; institution: Institution };

/** The foundation's institutions, each with the schools it runs. */
export function Schools({ foundation }: { foundation: string }) {
  const { query, units } = useDirectory();
  const [step, setStep] = useState<Step>();
  const [open, setOpen] = useState<string>();
  const institutions = useQuery({
    queryKey: ["institutions", foundation],
    queryFn: () =>
      everyPage<Institution>((cursor) =>
        ok(listInstitutions({ foundationId: foundation, cursor, limit: 200 }, readOptions)),
      ),
  });
  const error = institutions.error ?? query.error;
  if (error)
    return (
      <Card>
        <ListError
          message={consoleError(error)}
          onRetry={() => void Promise.all([institutions.refetch(), query.refetch()])}
        />
      </Card>
    );
  if (!institutions.data)
    return (
      <Card>
        <ListLoading columns={3} />
      </Card>
    );
  const picked = units.find((unit) => unit.id === open);
  const close = () => setStep(undefined);
  return (
    <>
      {institutions.data.map((institution) => (
        <Block key={institution.id}>
          <RecordList<UnitSummary>
            title={institution.name}
            actions={
              <>
                <Button
                  variant="ghost"
                  onClick={() => setStep({ kind: "institution", institution })}
                >
                  {m.console_rename()}
                </Button>
                <Button onClick={() => setStep({ kind: "unit", institution })}>
                  {m.console_unit_new()}
                </Button>
              </>
            }
            pages={{
              items: units.filter((unit) => unit.institutionId === institution.id),
              loading: query.isPending,
              error: null,
              retry: () => void query.refetch(),
              more: undefined,
              loadingMore: false,
            }}
            columns={[
              { label: m.console_unit(), main: true },
              { label: "NPSN", width: "w-28", hide: "@xl" },
              { label: "NSM", width: "w-32", hide: "@2xl" },
              { label: m.console_unit_level(), width: "w-24", strong: true },
            ]}
            row={(unit) => ({
              key: unit.id,
              onClick: () => setOpen(unit.id),
              cells: [
                <span key="name" className="flex min-w-0 items-center gap-3">
                  <OrgAvatar name={unit.name} size="md" />
                  <span className="truncate">{unit.name}</span>
                </span>,
                unit.npsn ?? "–",
                unit.nsm ?? "–",
                levels[unit.level],
              ],
            })}
            empty={{ title: m.console_units_none(), description: m.console_units_none_next() }}
          />
        </Block>
      ))}
      {institutions.data.length ? (
        <Block>
          <Button onClick={() => setStep({ kind: "institution" })}>
            {m.console_institution_new()}
          </Button>
        </Block>
      ) : (
        <Card>
          <EmptyState
            title={m.console_institutions_none()}
            description={m.console_institutions_none_next()}
            action={
              <Button variant="primary" onClick={() => setStep({ kind: "institution" })}>
                {m.console_institution_new()}
              </Button>
            }
          />
        </Card>
      )}
      {step?.kind === "institution" && (
        <InstitutionForm foundation={foundation} institution={step.institution} onClose={close} />
      )}
      {step?.kind === "unit" && <UnitForm institution={step.institution.id} onClose={close} />}
      {picked && (
        <UnitSheet
          unit={picked}
          institutions={institutions.data}
          onClose={() => setOpen(undefined)}
        />
      )}
    </>
  );
}
