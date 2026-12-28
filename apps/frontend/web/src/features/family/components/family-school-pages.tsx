import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { BarCompare } from "@cendekia/ui/charts/bar-compare";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Textarea } from "@cendekia/ui/components/textarea";
import { type Slot, WeekGrid } from "@cendekia/ui/components/week-grid";
import {
  CalendarIcon,
  DocumentTextIcon,
  FingerPrintIcon,
  MegaphoneIcon,
} from "@heroicons/react/24/outline";
import { useState } from "react";
import { toast } from "sonner";

import { ExportMenu } from "~/components/data-transfer/export-menu";
import { StatusWord } from "~/components/display/status-word";

import { CHILD_GRADES, CHILD_SCHEDULE, demoFamilyData, useFamilyState } from "../hooks/demo-family";
import { FamilyLiveGate } from "./family-live-gate";
import { MonthGrid } from "./month-grid";

const DOC_ICON = <DocumentTextIcon />;
const FINGERPRINT_ICON = <FingerPrintIcon />;
const CALENDAR_ICON = <CalendarIcon />;
const MEGAPHONE_ICON = <MegaphoneIcon />;

export const FAMILY_GRADES = CHILD_GRADES.map(({ subject, score }) => ({
  label: subject,
  value: score,
}));
const { child } = demoFamilyData();
export function reportTable() {
  return {
    header: [m.portal_subject(), m.portal_score()],
    rows: FAMILY_GRADES.map(({ label, value }) => [label, value]),
  };
}
export function FamilyReportCardPage({ onNavigate }: { onNavigate?: (route: string) => void }) {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_report_cards()} />;
  }
  return <FamilyReportCardView onNavigate={onNavigate ?? (() => {})} />;
}

function FamilyReportCardView({ onNavigate }: { onNavigate: (route: string) => void }) {
  return (
    <Page>
      <PageHeader title={m.nav_report_cards()} meta={[m.portal_first_semester_midterm()]} />
      <Block className="grid gap-3 @5xl:grid-cols-12">
        <Card className="@5xl:col-span-7">
          <CardHeader
            icon={DOC_ICON}
            title={m.portal_student_grades({ name: child.name })}
            description={m.portal_midterm_report_issued_nov_21()}
          />
          <CardBody>
            <BarCompare
              data={FAMILY_GRADES}
              current="value"
              names={{ value: m.portal_score() }}
              format={formatNumber}
              labelFormat={formatNumber}
              height={240}
            />
          </CardBody>
        </Card>
        <Card className="@5xl:col-span-5">
          <CardHeader title={m.portal_homeroom_note()} description={child.homeroom} />
          <CardBody>
            <p className="text-sm">{m.portal_teacher_note({ name: child.name })}</p>
          </CardBody>
          <CardFooter actions>
            <ExportMenu
              subject={m.portal_report_card()}
              label={m.family_download()}
              kind="document"
              table={reportTable}
            />
            <Button variant="ghost" onClick={() => onNavigate("/messages/inbox")}>
              {m.family_ask_homeroom()}
            </Button>
          </CardFooter>
        </Card>
      </Block>
    </Page>
  );
}

const ATTENDANCE_TONES: Record<number, "off" | "warn" | "good"> = {
  1: "off",
  7: "off",
  8: "off",
  2: "good",
  3: "good",
  4: "good",
  5: "good",
  6: "good",
  9: "good",
};

export function FamilyAttendancePage() {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_attendance_record()} />;
  }
  return <FamilyAttendanceView />;
}

export function FamilyAttendanceView() {
  const { leave, repo } = useFamilyState();
  const [asking, setAsking] = useState(false);

  return (
    <Page>
      <PageHeader title={m.nav_attendance_record()} meta={[m.portal_november_2026()]} />
      <Block className="grid gap-3 @4xl:grid-cols-2">
        <Card>
          <CardHeader icon={FINGERPRINT_ICON} title={m.portal_november()} />
          <CardBody>
            <MonthGrid
              year={2026}
              month={10}
              today={9}
              label={m.portal_attendance_label({ name: child.name })}
              tone={ATTENDANCE_TONES}
            />
          </CardBody>
        </Card>
        <Card>
          <CardHeader
            title={m.portal_absence_request()}
            description={m.portal_submit_before_07_00()}
          />
          <CardBody>
            <div className="flex flex-col gap-2 text-sm">
              {leave ? (
                <span className="flex items-center gap-2">
                  <StatusWord>{m.portal_waiting()}</StatusWord>
                  {leave}
                </span>
              ) : (
                <span>{m.portal_leave_hint()}</span>
              )}
            </div>
          </CardBody>
          {!leave && (
            <CardFooter actions>
              <Button variant="primary" onClick={() => setAsking(true)}>
                {m.family_request_leave()}
              </Button>
            </CardFooter>
          )}
          <LeaveRequestSheet
            open={asking}
            onOpenChange={setAsking}
            onSaved={(summary) => repo.save({ leave: summary })}
          />
        </Card>
      </Block>
    </Page>
  );
}

function LeaveRequestSheet({
  open,
  onOpenChange,
  onSaved,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSaved: (summary: string) => void;
}) {
  const [kind, setKind] = useState<string>(m.portal_sick_leave());
  const [date, setDate] = useState("2026-11-10");
  const [note, setNote] = useState("");
  const [files, setFiles] = useState<File[]>([]);

  const submit = () => {
    if (!date) return;
    onSaved(`${kind}, ${formatDate(new Date(date))}`);
    toast.success(m.portal_leave_sent());
    onOpenChange(false);
  };

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{m.family_request_leave()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <div className="flex flex-col gap-4">
            <Field label={m.portal_reason()}>
              <Select
                aria-label={m.portal_reason()}
                value={kind}
                onValueChange={setKind}
                options={[
                  { value: m.portal_sick_leave(), label: m.portal_sick_leave() },
                  { value: m.portal_family_leave(), label: m.portal_family_leave() },
                  { value: m.portal_other(), label: m.portal_other() },
                ]}
              />
            </Field>
            <Field label={m.portal_date()}>
              <DatePicker
                label={m.portal_date()}
                value={date}
                onChange={setDate}
                today="2026-11-09"
              />
            </Field>
            <Field label={m.portal_details()} hint={m.portal_optional()}>
              <Textarea rows={3} value={note} onChange={(event) => setNote(event.target.value)} />
            </Field>
            <Field label={m.portal_photo_of_the_note()} hint={m.portal_optional()}>
              <FileDrop
                files={files}
                onFiles={setFiles}
                maxBytes={5 * 1024 * 1024}
                hint={m.portal_photo_or_pdf_up_to()}
              />
            </Field>
          </div>
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" onClick={() => onOpenChange(false)}>
            {m.family_cancel()}
          </Button>
          <Button variant="primary" className="ml-auto" onClick={submit}>
            {m.family_save()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

const WEEK_REST = [
  ["MTK", "B. Indo", "IPAS", "PPKn"],
  ["B. Indo", "PJOK", "MTK", "PAI"],
  ["B. Sunda", "B. Indo", "SBdP", "Pramuka"],
  ["PJOK", "IPAS", "PAI", "B. Indo"],
  ["IPAS", "MTK", "PPKn", "SBdP"],
];
export function FamilySchedulePage() {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_schedule()} />;
  }
  return <FamilyScheduleView />;
}

export function FamilyScheduleView() {
  return (
    <Page>
      <PageHeader title={m.nav_schedule()} />
      <Block className="flex flex-col gap-3">
        <Card>
          <CardHeader
            icon={CALENDAR_ICON}
            title={m.portal_class_label({ code: child.classCode })}
            description={m.family_semester()}
          />
          <div className="px-3 pb-3">
            <WeekGrid
              days={[
                m.portal_mon(),
                m.portal_tue(),
                m.portal_wed(),
                m.portal_thu(),
                m.portal_fri(),
              ]}
              today={0}
              now={[CHILD_SCHEDULE.findIndex((item) => item.state === "now"), 0]}
              periods={CHILD_SCHEDULE.map(({ time }) => ({ time }))}
              slots={CHILD_SCHEDULE.map(({ title, meta }, index) => {
                const row: Slot[] = [{ title, sub: meta, tone: "blue" }];
                for (const subject of WEEK_REST[index] ?? [])
                  row.push({ title: subject, tone: "teal" });
                return row;
              })}
            />
          </div>
        </Card>
        <Notice title={m.portal_bring_your_pe_kit_tomorrow()} />
      </Block>
    </Page>
  );
}

const OTHER_ANNOUNCEMENTS = [
  {
    title: m.portal_mawlid_holiday(),
    when: m.portal_yesterday(),
    body: m.portal_school_is_closed_thursday_nov(),
  },
  {
    title: m.portal_first_semester_midterm_schedule(),
    when: m.portal_nov_6(),
    body: m.portal_grades_4_6_have_midterms(),
  },
] as const;

export function FamilyAnnouncementsPage() {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_announcements()} />;
  }
  return <FamilyAnnouncementsView />;
}

export function FamilyAnnouncementsView() {
  const { rsvp, repo } = useFamilyState();
  const setRsvp = (reply: string) => repo.save({ rsvp: reply });

  return (
    <Page>
      <PageHeader title={m.nav_announcements()} />
      <Block className="flex flex-col gap-3">
        <Card>
          <CardHeader
            icon={MEGAPHONE_ICON}
            title={m.portal_midterm_report_collection()}
            description={m.portal_from_school_monday_07_00()}
          />
          <CardBody>
            <p className="text-sm">{m.portal_collection_details()}</p>
          </CardBody>
          <CardFooter actions>
            {rsvp ? (
              <StatusWord>{rsvp}</StatusWord>
            ) : (
              <>
                <Button variant="primary" onClick={() => setRsvp(m.portal_attending())}>
                  {m.family_rsvp_yes()}
                </Button>
                <Button variant="ghost" onClick={() => setRsvp(m.portal_unable_to_attend())}>
                  {m.family_rsvp_no()}
                </Button>
              </>
            )}
          </CardFooter>
        </Card>
        {OTHER_ANNOUNCEMENTS.map((item) => (
          <Card key={item.title}>
            <CardHeader title={item.title} description={item.when} />
            <CardBody>
              <p className="text-sm text-muted-foreground">{item.body}</p>
            </CardBody>
          </Card>
        ))}
      </Block>
    </Page>
  );
}
