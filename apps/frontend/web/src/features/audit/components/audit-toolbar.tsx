import { formatIsoDate } from "@cendekia/i18n";
import { actionName } from "@cendekia/i18n/audit";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { FilterChip, Toolbar } from "@cendekia/ui/components/toolbar";
import { useState } from "react";

import { schoolActions, type Filter, type Person } from "../model/filter";

export type View = "changes" | "reads";

const actions = [
  { value: "", label: m.audit_all_actions() },
  ...schoolActions.map((action) => ({ value: action, label: actionName(action) })),
];

export function AuditToolbar({
  view,
  onView,
  filter,
  onFilter,
  people,
}: {
  view: View;
  /** Left out for a reader who may not see who opened personal data. */
  onView?: (view: View) => void;
  filter: Filter;
  onFilter: (filter: Filter) => void;
  people: readonly Person[];
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const set = (part: Partial<Filter>) => onFilter({ ...filter, ...part });
  return (
    <Toolbar<View>
      inset
      className="border-b"
      status={
        onView && {
          label: m.audit_view(),
          value: view,
          onChange: (next) => {
            // Reads have no kind of work and no single record to look for.
            if (next === "reads") set({ action: "", record: "" });
            onView(next);
          },
          options: [
            { value: "changes", label: m.audit_view_changes() },
            { value: "reads", label: m.audit_view_reads() },
          ],
        }
      }
      filters={
        <>
          {filter.record && (
            <FilterChip
              label={m.audit_filter_record()}
              value={m.audit_filter_record_value()}
              onClear={() => set({ record: "" })}
            />
          )}
          <DatePicker
            label={m.prepaid_from()}
            placeholder={m.kit_filter_from()}
            clearable
            value={filter.from}
            max={filter.to || today}
            onChange={(from) => set({ from })}
            className="w-[calc(50%-0.25rem)] sm:w-36"
          />
          <DatePicker
            label={m.prepaid_to()}
            placeholder={m.kit_filter_to()}
            clearable
            value={filter.to}
            min={filter.from || undefined}
            max={today}
            onChange={(to) => set({ to })}
            className="w-[calc(50%-0.25rem)] sm:w-36"
          />
          {people.length > 0 && (
            <SearchSelect
              aria-label={m.console_audit_actor()}
              className="w-full sm:w-40"
              value={filter.person}
              onValueChange={(person) => set({ person })}
              placeholder={m.audit_all_people()}
              options={[
                { value: "", label: m.audit_all_people() },
                ...people.map((person) => ({ value: person.id, label: person.name })),
              ]}
            />
          )}
          {view === "changes" && (
            <SearchSelect
              aria-label={m.audit_filter_action()}
              className="w-full sm:w-40"
              value={filter.action}
              onValueChange={(action) => set({ action })}
              placeholder={m.audit_all_actions()}
              options={actions}
            />
          )}
        </>
      }
    />
  );
}
