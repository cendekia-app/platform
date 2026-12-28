import type { AttendanceRule } from "@cendekia/api-client/search";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { CalendarCheckIcon, PencilSimpleIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { FormError, problemCode } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { useRepositories } from "~/providers/repositories";

import { LoadingRecords, ReadError } from "./read-state";
import { TaskList } from "./task-list";

const calendar = <CalendarCheckIcon />;
const editTitle = (rule: AttendanceRule) =>
  rule.kind === "alpa" ? m.search_edit_absence() : m.search_edit_late();

export function RulesPage({ unit, manage }: { unit: string; manage: boolean }) {
  const { search } = useRepositories();
  const [editing, edit] = useState<AttendanceRule>();
  const query = useQuery({
    queryKey: ["search", unit, "rules"],
    queryFn: () => search.rules(unit),
    gcTime: 0,
    retry: false,
  });
  if (query.isError) return <ReadError error={query.error} refetch={query.refetch} />;
  const refresh = () => void query.refetch();
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.search_rules()} />
      <Block>
        {query.isPending ? (
          <LoadingRecords />
        ) : (
          <div className="grid items-start gap-3 lg:grid-cols-12">
            <Card className="lg:col-span-5">
              <CardHeader icon={calendar} title={m.search_rule_list()} />
              <CardBody>
                <ul className="divide-y">
                  {query.data.rules.map((rule) => (
                    <li key={rule.kind} className="grid gap-2 py-4 first:pt-0 last:pb-0">
                      <div className="flex flex-wrap items-center gap-3">
                        <h3 className="text-sm font-medium">
                          {rule.kind === "alpa" ? m.search_absence() : m.search_late()}
                        </h3>
                        <Badge tone={rule.enabled ? "success" : "neutral"}>
                          {rule.enabled ? m.search_on() : m.search_off()}
                        </Badge>
                      </div>
                      <p className="text-sm text-muted-foreground">
                        {rule.days === 0
                          ? m.search_unset()
                          : rule.kind === "alpa"
                            ? m.search_alpa_rule({ days: rule.days })
                            : m.search_late_rule({ days: rule.days })}
                      </p>
                      {manage && (
                        <div>
                          <Button onClick={() => edit(rule)}>
                            <PencilSimpleIcon aria-hidden />
                            {editTitle(rule)}
                          </Button>
                        </div>
                      )}
                    </li>
                  ))}
                </ul>
              </CardBody>
            </Card>
            <div className="min-w-0 lg:col-span-7">
              <TaskList rows={query.data.log} refresh={refresh} />
            </div>
          </div>
        )}
      </Block>
      {manage && editing && (
        <EditRule rule={editing} unit={unit} close={() => edit(undefined)} refresh={refresh} />
      )}
    </Page>
  );
}

function EditRule({
  unit,
  rule,
  close,
  refresh,
}: {
  unit: string;
  rule: AttendanceRule;
  close: () => void;
  refresh: () => void;
}) {
  const { search } = useRepositories();
  const [days, pick] = useState(rule.days);
  const preview = useQuery({
    queryKey: ["search", unit, "preview", rule.kind, days],
    queryFn: () => search.preview(unit, rule.kind, days),
    enabled: days > 0,
    gcTime: 0,
    retry: false,
  });
  return (
    <FormDialog
      title={editTitle(rule)}
      submit={m.search_save()}
      onClose={close}
      send={async (_, form) => {
        const enabled = form.has("enabled");
        if (enabled && !preview.isSuccess) throw new FormError(m.search_preview_required());
        try {
          return await search.save(unit, rule.kind, { days, enabled, version: rule.version });
        } catch (error) {
          if (problemCode(error) === "rule-changed") {
            refresh();
            throw new FormError(m.search_rule_changed());
          }
          throw error;
        }
      }}
      onSaved={() => {
        refresh();
        close();
        toast.success(m.search_saved());
      }}
    >
      {(errors, changed) => (
        <>
          <Field label={m.search_threshold()} hint={m.search_hint()} error={errors.days}>
            <Select
              name="days"
              required
              value={days ? String(days) : ""}
              onValueChange={(v) => {
                pick(Number(v));
                changed();
              }}
              placeholder={m.search_choose()}
              options={Array.from({ length: 7 }, (_, i) => ({
                value: String(i + 1),
                label: m.search_days({ days: i + 1 }),
              }))}
            />
          </Field>
          {days > 0 && (
            <output className="block rounded-md bg-subtle p-3 text-sm tabular-nums">
              {preview.isPending ? (
                m.search_preview_loading()
              ) : preview.isError ? (
                <>
                  {m.search_trial_fail()}{" "}
                  <Button type="button" variant="ghost" onClick={() => void preview.refetch()}>
                    {m.error_retry()}
                  </Button>
                </>
              ) : preview.data.count === 0 ? (
                m.search_trial_zero()
              ) : (
                m.search_trial({ count: formatNumber(preview.data.count) })
              )}
            </output>
          )}
          <div>
            <label className="flex min-h-11 items-center gap-3 text-sm font-medium">
              <Checkbox name="enabled" defaultChecked={rule.enabled} />
              {m.search_use()}
            </label>
            <p className="text-sm text-muted-foreground">{m.search_no_replay()}</p>
          </div>
        </>
      )}
    </FormDialog>
  );
}
