import type { ConductPolicy, ConductReport } from "@cendekia/api-client/affairs";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { NotebookIcon, PlusIcon, ShieldCheckIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState, Pager } from "~/components/directory/directory-card";
import { MissingDialog } from "~/components/forms/ask-dialog";
import { FormDialog } from "~/components/forms/form-sheet";
import { PickUnit } from "~/components/states/pick-unit";
import { usePages } from "~/hooks/use-pages";
import { formText } from "~/lib/form-text";

import { affairsApi, keys, type ReportState } from "../hooks/affairs-api";
import { usePupils } from "../hooks/use-pupils";
import { ConcludeSheet } from "./conclude-sheet";
import { PupilField } from "./pupil-fields";
import { RecordPage } from "./record-page";
import { ReportDetail } from "./report-detail";
import { ReportList } from "./report-list";
import { ReportSheet } from "./report-sheet";

type Props = { unit: string | null; canWrite: boolean };

/** Breaches of the school rules (spec 0042). `murid` is the pupil whose record is open. */
export function ConductPage({ unit, canWrite }: Props) {
  const [pupil, open] = useQueryState("murid", parseAsString.withOptions({ history: "push" }));
  if (!unit) return <PickUnit title={m.nav_conduct()} />;
  if (pupil)
    return (
      <RecordPage
        key={`${unit} ${pupil}`}
        unit={unit}
        studentId={pupil}
        onBack={() => void open(null)}
      />
    );
  return <Conduct key={unit} {...{ unit, canWrite }} onRecord={(id) => void open(id)} />;
}

type Asking =
  | { kind: "add" | "find" }
  | { kind: "read" | "edit" | "conclude"; report: ConductReport };
type View = "all" | NonNullable<ReportState>;

function Conduct({
  unit,
  canWrite,
  onRecord,
}: {
  unit: string;
  canWrite: boolean;
  onRecord: (studentId: string) => void;
}) {
  const client = useQueryClient();
  const [view, show] = useState<View>("open");
  const { cursor, first, pager } = usePages();
  const [asking, ask] = useState<Asking>();
  const state = view === "all" ? undefined : view;
  const query = useQuery({
    queryKey: [...keys.reports(unit), view, cursor],
    queryFn: () => affairsApi.reports(unit, state, cursor),
  });
  const policy = useQuery({ queryKey: keys.policy(unit), queryFn: () => affairsApi.policy(unit) });
  const { classes } = usePupils(unit, "");
  const mayOpen = (classId: string) => classes.some(({ id, open }) => open && id === classId);
  const close = () => ask(undefined);
  const saved = (message: string) => {
    void client.invalidateQueries({ queryKey: keys.reports(unit) });
    close();
    toast.success(message);
  };
  const reopen = () => {
    void query.refetch();
    close();
  };
  const add = canWrite && (
    <Button variant="primary" disabled={!policy.data} onClick={() => ask({ kind: "add" })}>
      <PlusIcon aria-hidden />
      {m.aff_conduct_add()}
    </Button>
  );
  const rules = policy.data?.rules ?? [];
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_conduct()}
        actions={
          <>
            {classes.some(({ open }) => open) && (
              <Button onClick={() => ask({ kind: "find" })}>
                <NotebookIcon aria-hidden />
                {m.aff_record()}
              </Button>
            )}
            {add}
          </>
        }
      />
      <Segmented<View>
        className="self-start"
        label={m.aff_conduct_view()}
        value={view}
        onChange={(next) => {
          show(next);
          first();
        }}
        options={[
          { value: "open", label: m.aff_conduct_open() },
          { value: "concluded", label: m.aff_conduct_done() },
          { value: "all", label: m.aff_conduct_all() },
        ]}
      />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              query.data?.items.length === 0 ? (
                view === "open" ? (
                  <EmptyState icon={<ShieldCheckIcon />} title={m.aff_conduct_empty_open()} />
                ) : (
                  <EmptyState
                    title={m.aff_conduct_empty()}
                    description={m.aff_conduct_empty_hint()}
                  />
                )
              ) : undefined
            }
          >
            {({ items }) => (
              <ReportList items={items} onOpen={(report) => ask({ kind: "read", report })} />
            )}
          </ListState>
          <Pager {...pager(query.data?.nextCursor)} />
        </Card>
      </Block>
      {asking && (
        <Forms
          {...{ unit, canWrite, rules, asking, ask, saved, close, reopen, mayOpen, onRecord }}
        />
      )}
    </Page>
  );
}

/** What is open on top of the list. */
function Forms({
  unit,
  canWrite,
  rules,
  asking,
  ask,
  saved,
  close,
  reopen,
  mayOpen,
  onRecord,
}: {
  unit: string;
  canWrite: boolean;
  rules: ConductPolicy["rules"];
  asking: Asking;
  ask: (next: Asking) => void;
  saved: (message: string) => void;
  close: () => void;
  reopen: () => void;
  mayOpen: (classId: string) => boolean;
  onRecord: (studentId: string) => void;
}) {
  return (
    <>
      {asking.kind === "add" &&
        (rules.length ? (
          <ReportSheet
            {...{ unit, rules }}
            onSaved={() => saved(m.aff_conduct_added())}
            onClose={close}
          />
        ) : (
          <MissingDialog
            title={m.aff_rules_empty()}
            lines={[m.aff_rules_empty_read()]}
            onClose={close}
          />
        ))}
      {asking.kind === "find" && (
        <FindSheet
          unit={unit}
          onFound={(id) => {
            close();
            onRecord(id);
          }}
          onClose={close}
        />
      )}
      {asking.kind === "read" && (
        <ReportDetail
          report={asking.report}
          onEdit={
            canWrite && asking.report.canEdit
              ? () => ask({ kind: "edit", report: asking.report })
              : undefined
          }
          onConclude={
            canWrite && asking.report.canConclude
              ? () => ask({ kind: "conclude", report: asking.report })
              : undefined
          }
          onRecord={
            mayOpen(asking.report.classId) ? () => onRecord(asking.report.pupil.id) : undefined
          }
          onClose={close}
        />
      )}
      {asking.kind === "edit" && (
        <ReportSheet
          {...{ unit, rules, report: asking.report }}
          onSaved={() => saved(m.aff_conduct_saved())}
          onClose={reopen}
        />
      )}
      {asking.kind === "conclude" && (
        <ConcludeSheet
          {...{ unit, report: asking.report }}
          onSaved={() => saved(m.aff_conduct_concluded())}
          onClose={reopen}
        />
      )}
    </>
  );
}

/** Chooses the pupil whose record to open, among the classes this person may read. */
function FindSheet({
  unit,
  onFound,
  onClose,
}: {
  unit: string;
  onFound: (studentId: string) => void;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={m.aff_record()}
      submit={m.aff_record_open()}
      send={(_, form) => Promise.resolve(formText(form, "studentId"))}
      onSaved={onFound}
      onClose={onClose}
    >
      {(errors, changed) => (
        <PupilField unit={unit} onlyOpen error={errors.studentId} onChange={changed} />
      )}
    </FormDialog>
  );
}
