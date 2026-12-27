import type { ClassReportLine } from "@cendekia/api-client/grading";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Tag } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { FilesIcon } from "@phosphor-icons/react";
import { useQuery, type UseQueryResult } from "@tanstack/react-query";
import { parseAsString, useQueryStates } from "nuqs";
import type { ComponentProps } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { SemesterSelect } from "~/components/forms/semester-select";
import { PageMessage } from "~/components/states/page-message";
import { useSemester } from "~/hooks/use-semester";

import { gradingApi, keys } from "../hooks/grading-api";
import { reportState } from "../model/state";
import { CardsView } from "./cards-view";
import { ClassReportView, type ReportAccess } from "./class-report-view";

const parameters = { semester: parseAsString, rombel: parseAsString, lihat: parseAsString };

type Props = {
  can: ReportAccess;
  /** Opens the scores of one subject. */
  onBook: (semester: string, teaching: string) => void;
};

/** Report cards per class (spec 0033): whose turn it is, what is missing, and the paper itself. */
export function ReportCardsPage({ unit, ...props }: Props & { unit: string | null }) {
  if (unit) return <Reports key={unit} unit={unit} {...props} />;
  return (
    <Page>
      <PageHeader title={m.nav_report_cards()} />
      <Block>
        <PageMessage>{m.sub_pick_unit()}</PageMessage>
      </Block>
    </Page>
  );
}

function Reports({ unit, can, onBook }: Props & { unit: string }) {
  const [asked, ask] = useQueryStates(parameters, { history: "push" });
  const { query, items, semester } = useSemester(unit, asked.semester);
  const classes = useQuery({
    queryKey: keys.reports(unit, semester?.id ?? ""),
    queryFn: () => gradingApi.reports(unit, semester?.id ?? ""),
    enabled: !!semester,
  });
  const picker = semester && (
    <SemesterSelect
      items={items}
      value={semester.id}
      onChange={(id) => void ask({ semester: id, rombel: null, lihat: null })}
    />
  );
  // A homeroom teacher has one class, so the page opens on it.
  const only = !can.publish && classes.data?.length === 1 ? classes.data[0]?.classGroupId : null;
  const open = asked.rombel ?? only;
  if (semester && open)
    return (
      <OpenClass
        unit={unit}
        semester={semester}
        open={open}
        pupil={asked.lihat}
        can={can}
        picker={only ? picker : undefined}
        onBack={only ? undefined : () => void ask({ rombel: null })}
        onCards={(pupil) => void ask({ semester: semester.id, rombel: open, lihat: pupil })}
        onPupil={(id) => void ask({ lihat: id }, { history: "replace" })}
        onClass={() => void ask({ lihat: null })}
        onBook={onBook}
      />
    );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_report_cards()} />
      <Block>
        <Card>
          {semester ? (
            <>
              <Toolbar inset className="border-b" filters={picker} />
              <ClassList
                classes={classes}
                all={can.publish}
                onOpen={(rombel) => void ask({ semester: semester.id, rombel })}
              />
            </>
          ) : (
            <ListState query={query} explain={errorMessage}>
              {() => (
                <EmptyState title={m.grd_no_semester()} description={m.grd_no_semester_hint()} />
              )}
            </ListState>
          )}
        </Card>
      </Block>
    </Page>
  );
}

/** One class: its report cards on paper once a pupil is chosen, otherwise how far each subject is. */
function OpenClass({
  unit,
  semester,
  open,
  pupil,
  can,
  picker,
  onBack,
  onCards,
  onPupil,
  onClass,
  onBook,
}: Props &
  Pick<ComponentProps<typeof ClassReportView>, "semester" | "picker" | "onBack" | "onCards"> & {
    unit: string;
    open: string;
    pupil: string | null;
    onPupil: ComponentProps<typeof CardsView>["onPupil"];
    onClass: () => void;
  }) {
  if (pupil)
    return (
      <CardsView
        unit={unit}
        semester={semester}
        classGroup={open}
        pupil={pupil}
        onPupil={onPupil}
        onBack={onClass}
      />
    );
  return (
    <ClassReportView
      key={`${semester.id}:${open}`}
      unit={unit}
      semester={semester}
      classGroup={open}
      can={can}
      picker={picker}
      onBack={onBack}
      onCards={onCards}
      onBook={(teaching) => onBook(semester.id, teaching)}
    />
  );
}

function ClassList({
  classes,
  all,
  onOpen,
}: {
  classes: UseQueryResult<ClassReportLine[]>;
  all: boolean;
  onOpen: (classGroup: string) => void;
}) {
  return (
    <ListState
      query={classes}
      explain={errorMessage}
      empty={
        classes.data?.length === 0 ? (
          <EmptyState
            icon={<FilesIcon />}
            title={all ? m.rep_empty() : m.rep_empty_own()}
            description={all ? undefined : m.rep_empty_own_hint()}
          />
        ) : undefined
      }
    >
      {(rows) => (
        <DataList
          columns={columns}
          rows={rows.map((row) => ({
            key: row.classGroupId,
            cells: cells(row),
            onClick: () => onOpen(row.classGroupId),
          }))}
        />
      )}
    </ListState>
  );
}

const columns: DataColumn[] = [
  { label: m.rep_class(), main: true },
  { label: m.rep_homeroom(), width: "w-48", hide: "@2xl" },
  { label: m.rep_subjects(), width: "w-28", hide: "@xl" },
  { label: m.rep_status(), width: "w-44", strong: true },
];

function cells(row: ClassReportLine) {
  const state = reportState(row);
  return [
    <span key="name" className="flex min-w-0 items-center gap-2">
      <span>{row.classGroupName}</span>
      <Tag>{row.gradeLevelName}</Tag>
    </span>,
    row.homeroomName ?? m.rep_no_homeroom(),
    m.grd_of({
      done: formatNumber(row.subjectsHandedIn),
      all: formatNumber(row.subjects),
    }),
    <Badge key="state" tone={state.tone}>
      {state.label}
    </Badge>,
  ];
}
