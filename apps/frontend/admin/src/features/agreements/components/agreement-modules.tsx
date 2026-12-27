import {
  createActivation,
  listActivations,
  listModuleCatalogue,
  updateActivation,
  type Activation,
  type Agreement,
  type ModuleCatalogueItem,
} from "@cendekia/api-client/entitlement";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { ListError } from "@cendekia/ui/components/list-state";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Section } from "~/components/detail-sheet";
import { FormSheet, text } from "~/components/form-sheet";
import { UnitField } from "~/components/record-fields";
import {
  consoleError,
  everyPage,
  matchOptions,
  ok,
  readOptions,
  writeOptions,
} from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";

const states: Record<Activation["state"], { tone: BadgeTone; label: () => string }> = {
  active: { tone: "success", label: m.console_state_active },
  read_only: { tone: "warning", label: m.prepaid_readonly },
  not_active: { tone: "neutral", label: m.prepaid_inactive },
};

const useCatalogue = () =>
  useQuery({
    queryKey: ["modules"],
    staleTime: Infinity,
    queryFn: () =>
      everyPage<ModuleCatalogueItem>((cursor) =>
        ok(listModuleCatalogue({ limit: 200, cursor }, readOptions)),
      ),
  });

/** The modules a licence turns on, school by school, with the dates each runs. */
export function AgreementModules({ agreement }: { agreement: Agreement }) {
  const [editing, setEditing] = useState<Activation | "new">();
  const { nameOf } = useDirectory();
  const catalogue = useCatalogue();
  const activations = useQuery({
    queryKey: ["activations", agreement.id],
    queryFn: () =>
      everyPage<Activation>((cursor) =>
        ok(listActivations(agreement.id, { limit: 200, cursor }, readOptions)),
      ),
  });
  const titleOf = (key: string) =>
    catalogue.data?.find((module) => module.key === key)?.title ?? key;
  const byUnit = Map.groupBy(activations.data ?? [], (activation) => activation.unitId);
  return (
    <Section
      title={m.prepaid_modules()}
      action={<Button onClick={() => setEditing("new")}>{m.console_module_add()}</Button>}
    >
      {activations.isError ? (
        <ListError
          message={consoleError(activations.error)}
          onRetry={() => void activations.refetch()}
        />
      ) : activations.isPending ? (
        <Skeleton className="h-24" />
      ) : byUnit.size === 0 ? (
        <p className="rounded-lg bg-subtle px-4 py-6 text-center text-sm text-muted-foreground">
          {m.console_modules_none()}
        </p>
      ) : (
        [...byUnit].map(([unit, rows]) => (
          <div key={unit} className="overflow-hidden rounded-lg shadow-ring">
            <p className="bg-subtle px-4 py-2 text-sm font-medium">{nameOf(unit)}</p>
            <ul className="divide-y">
              {rows.map((row) => (
                <li key={row.id}>
                  <button
                    type="button"
                    onClick={() => setEditing(row)}
                    className="flex w-full items-center gap-3 px-4 py-2.5 text-left text-sm outline-none hover:bg-subtle focus-visible:shadow-focus"
                  >
                    <span className="grid min-w-0 flex-1">
                      <span className="truncate">{titleOf(row.module)}</span>
                      <span className="text-xs text-muted-foreground tabular">
                        {m.student_range({
                          from: formatDate(new Date(row.startsOn)),
                          to: formatDate(new Date(row.endsOn)),
                        })}
                      </span>
                    </span>
                    <Badge tone={states[row.state].tone}>{states[row.state].label()}</Badge>
                  </button>
                </li>
              ))}
            </ul>
          </div>
        ))
      )}
      {editing && (
        <ModuleForm
          agreement={agreement}
          activation={editing === "new" ? undefined : editing}
          title={editing === "new" ? m.console_module_add() : titleOf(editing.module)}
          modules={catalogue.data ?? []}
          onClose={() => setEditing(undefined)}
        />
      )}
    </Section>
  );
}

function ModuleForm({
  agreement,
  activation,
  title,
  modules,
  onClose,
}: {
  agreement: Agreement;
  activation?: Activation;
  title: string;
  modules: ModuleCatalogueItem[];
  onClose: () => void;
}) {
  const limits = { min: agreement.startsOn, max: agreement.endsOn };
  return (
    <FormSheet
      title={title}
      description={activation ? m.console_module_stop_hint() : undefined}
      onClose={onClose}
      send={(form, key) => {
        const dates = {
          startsOn: text(form, "startsOn") ?? "",
          endsOn: text(form, "endsOn") ?? "",
        };
        return activation
          ? updateActivation(activation.id, dates, matchOptions(activation.version))
          : createActivation(
              agreement.id,
              {
                ...dates,
                module: text(form, "module") ?? "",
                unitId: text(form, "unitId") ?? "",
              },
              writeOptions(key),
            );
      }}
    >
      {(errors) => (
        <>
          {!activation && (
            <>
              <UnitField foundation={agreement.foundationId} error={errors.unitId} />
              <Field label={m.console_module()} error={errors.module}>
                <SearchSelect
                  name="module"
                  required
                  options={modules
                    .filter((module) => module.kind !== "core")
                    .map((module) => ({ value: module.key, label: module.title }))}
                />
              </Field>
            </>
          )}
          <div className="grid items-start gap-4 sm:grid-cols-2">
            <Field label={m.console_starts()} error={errors.startsOn}>
              <DatePicker
                name="startsOn"
                required
                {...limits}
                defaultValue={activation?.startsOn ?? agreement.startsOn}
              />
            </Field>
            <Field label={m.console_ends()} error={errors.endsOn}>
              <DatePicker
                name="endsOn"
                required
                {...limits}
                defaultValue={activation?.endsOn ?? agreement.endsOn}
              />
            </Field>
          </div>
        </>
      )}
    </FormSheet>
  );
}
