import type { CourseAccreditation, CourseProgramme } from "@cendekia/api-client/course";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { NotebookIcon, PencilSimpleIcon, PlusIcon, SealCheckIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { PickUnit } from "~/components/states/pick-unit";
import { programmeKinds } from "~/lib/course";
import { plainDay } from "~/lib/day-text";
import { formText } from "~/lib/form-text";

import { courseApi, keys } from "../hooks/course-api";
import { ProgrammeSheet } from "./programme-sheet";

/** The office keeps the programmes, the principal the accreditation of the provider. */
type ProgrammeAccess = { manage: boolean; accredit: boolean };

/** What the unit teaches, and its accreditation (0065 FR-001, FR-002). */
export function ProgrammesPage({ unit, can }: { unit: string | null; can: ProgrammeAccess }) {
  return unit ? (
    <Programmes key={unit} unit={unit} can={can} />
  ) : (
    <PickUnit title={m.nav_course_programmes()} />
  );
}

const columns: DataColumn[] = [
  { label: m.crs_programme(), main: true },
  { label: m.crs_kind(), width: "w-52", hide: "@xl" },
  { label: m.crs_pass(), width: "w-28", align: "right", hide: "@2xl" },
  { label: m.crs_materials(), width: "w-20", align: "right", strong: true },
];

type Asked = "new" | "accredit" | CourseProgramme;

function Programmes({ unit, can }: { unit: string; can: ProgrammeAccess }) {
  const client = useQueryClient();
  const [asked, ask] = useState<Asked>();
  const query = useQuery({
    queryKey: keys.programmes(unit),
    queryFn: () => courseApi.programmes(unit),
  });
  const close = () => ask(undefined);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: keys.all(unit) });
    toast.success(text);
    close();
  };
  const empty = query.data?.items.length === 0;
  const add = can.manage && (
    <Button variant="primary" className="pointer-coarse:min-h-11" onClick={() => ask("new")}>
      <PlusIcon aria-hidden />
      {m.crs_programme_new()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_course_programmes()} actions={!empty && add} />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              empty ? (
                <EmptyState
                  icon={<NotebookIcon />}
                  title={m.crs_programmes_none()}
                  description={can.manage ? m.crs_programmes_none_hint() : undefined}
                  action={add || undefined}
                />
              ) : undefined
            }
          >
            {({ items }) => (
              <DataList
                columns={columns}
                rows={items.map((programme) => ({
                  key: programme.id,
                  onClick: can.manage ? () => ask(programme) : undefined,
                  cells: [
                    <span key="name" className="flex min-w-0 flex-col items-start gap-0.5">
                      {programme.name}
                      <span className="font-normal text-muted-foreground @xl:hidden">
                        {programmeKinds[programme.kind]()}
                      </span>
                      {programme.archived && <Badge>{m.crs_archived()}</Badge>}
                    </span>,
                    programmeKinds[programme.kind](),
                    formatNumber(programme.pass),
                    formatNumber(programme.materials.length),
                  ],
                }))}
              />
            )}
          </ListState>
        </Card>
      </Block>
      {query.data && (
        <Block>
          <Accreditation
            now={query.data.accreditation}
            onChange={can.accredit ? () => ask("accredit") : undefined}
          />
        </Block>
      )}
      {(asked === "new" || typeof asked === "object") && (
        <ProgrammeSheet
          unit={unit}
          programme={asked === "new" ? undefined : asked}
          onSaved={() => settle(m.crs_programme_saved())}
          onClose={close}
        />
      )}
      {asked === "accredit" && query.data && (
        <AccreditationSheet
          unit={unit}
          now={query.data.accreditation}
          onSaved={() => settle(m.crs_accredited())}
          onClose={close}
        />
      )}
    </Page>
  );
}

function Accreditation({ now, onChange }: { now?: CourseAccreditation; onChange?: () => void }) {
  const change = onChange && (
    <Button className="pointer-coarse:min-h-11" onClick={onChange}>
      <PencilSimpleIcon aria-hidden />
      {m.crs_accredit()}
    </Button>
  );
  return (
    <Card>
      <CardHeader icon={<SealCheckIcon />} title={m.crs_accreditation()} actions={now && change} />
      {now ? (
        <div className="px-5 pb-3">
          <Facts
            items={[
              { label: m.crs_accreditation_number(), value: now.number },
              { label: m.crs_accreditation_until(), value: plainDay(now.until) },
            ]}
          />
        </div>
      ) : (
        <EmptyState
          title={m.crs_accreditation_none()}
          description={m.crs_accreditation_none_hint()}
          action={change}
        />
      )}
    </Card>
  );
}

function AccreditationSheet({
  unit,
  now,
  onSaved,
  onClose,
}: {
  unit: string;
  now?: CourseAccreditation;
  onSaved: () => void;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={m.crs_accredit()}
      submit={m.crs_accredit()}
      send={(_, form) =>
        courseApi.accredit(
          unit,
          { number: formText(form, "number"), until: formText(form, "until") },
          now,
        )
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.crs_accreditation_number()} error={errors.number}>
            <Input
              name="number"
              required
              maxLength={100}
              pattern=".*\S.*"
              defaultValue={now?.number}
            />
          </Field>
          <Field label={m.crs_accreditation_until()} error={errors.until}>
            <DatePicker name="until" required defaultValue={now?.until} onChange={changed} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
