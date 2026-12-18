import { m } from "@cendekia/i18n/messages";
import { BarCompare } from "@cendekia/ui/charts/bar-compare";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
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
import { WeekGrid } from "@cendekia/ui/components/week-grid";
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
import { Notice } from "~/components/feedback/notice";
import { Block, Page, PageHeader } from "~/components/page/page";

import { FamilyLiveGate } from "./family-live-gate";
import { MonthGrid } from "./month-grid";

const DOC_ICON = <DocumentTextIcon />;
const FINGERPRINT_ICON = <FingerPrintIcon />;
const CALENDAR_ICON = <CalendarIcon />;
const MEGAPHONE_ICON = <MegaphoneIcon />;

export const FAMILY_GRADES = [
  { label: "PAI", value: 88 },
  { label: "B. Indo", value: 84 },
  { label: "MTK", value: 76 },
  { label: "IPAS", value: 81 },
  { label: "PPKn", value: 79 },
  { label: "PJOK", value: 90 },
];

export function FamilyReportCardPage({ onNavigate }: { onNavigate?: (route: string) => void }) {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_report_cards()} />;
  }
  return <FamilyReportCardView onNavigate={onNavigate ?? (() => {})} />;
}

function FamilyReportCardView({ onNavigate }: { onNavigate: (route: string) => void }) {
  return (
    <Page>
      <PageHeader title={m.nav_report_cards()} meta={["Tengah semester ganjil"]} />
      <Block className="grid gap-3 @5xl:grid-cols-12">
        <Card className="@5xl:col-span-7">
          <CardHeader
            icon={DOC_ICON}
            title="Nilai Raka per mapel"
            description="Rapor tengah semester, terbit 21 Nov"
          />
          <CardBody>
            <BarCompare
              data={FAMILY_GRADES}
              current="value"
              names={{ value: "Nilai" }}
              format={(value) => String(value)}
              labelFormat={(value) => value.toLocaleString("id-ID")}
              height={240}
            />
          </CardBody>
        </Card>
        <Card className="@5xl:col-span-5">
          <CardHeader title="Catatan wali kelas" description="Siti Aminah" />
          <CardBody>
            <p className="text-sm">
              Raka rajin bertanya dan senang membantu teman. Perlu berlatih soal pecahan di rumah,
              10 menit sehari sudah cukup.
            </p>
          </CardBody>
          <CardFooter actions>
            <ExportMenu subject="rapor" label={m.family_download()} kind="document" />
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
  const [leave, setLeave] = useState<string | null>(null);
  const [asking, setAsking] = useState(false);

  return (
    <Page>
      <PageHeader title={m.nav_attendance_record()} meta={["November 2026"]} />
      <Block className="grid gap-3 @4xl:grid-cols-2">
        <Card>
          <CardHeader icon={FINGERPRINT_ICON} title="November" />
          <CardBody>
            <MonthGrid
              year={2026}
              month={10}
              today={9}
              label="Kehadiran Raka November"
              tone={ATTENDANCE_TONES}
            />
          </CardBody>
        </Card>
        <Card>
          <CardHeader title="Izin tidak masuk" description="Ajukan sebelum 07.00" />
          <CardBody>
            <div className="flex flex-col gap-2 text-sm">
              {leave ? (
                <span className="flex items-center gap-2">
                  <StatusWord>Menunggu</StatusWord>
                  {leave}
                </span>
              ) : (
                <span>
                  Pilih sakit atau izin, lampirkan foto surat bila ada. Wali kelas langsung
                  menerima.
                </span>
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
            onSaved={(summary) => setLeave(summary)}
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
  const [kind, setKind] = useState("Sakit");
  const [date, setDate] = useState("2026-11-10");
  const [note, setNote] = useState("");
  const [files, setFiles] = useState<File[]>([]);

  const submit = () => {
    if (!date) return;
    onSaved(`${kind}, ${date}`);
    toast.success("Pengajuan izin terkirim ke wali kelas");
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
            <Field label="Alasan">
              <Select
                aria-label="Alasan"
                value={kind}
                onValueChange={setKind}
                options={[
                  { value: "Sakit", label: "Sakit" },
                  { value: "Izin keluarga", label: "Izin keluarga" },
                  { value: "Lainnya", label: "Lainnya" },
                ]}
              />
            </Field>
            <Field label="Tanggal">
              <DatePicker label="Tanggal" value={date} onChange={setDate} today="2026-11-09" />
            </Field>
            <Field label="Keterangan" hint="Opsional">
              <Textarea rows={3} value={note} onChange={(event) => setNote(event.target.value)} />
            </Field>
            <Field label="Foto surat" hint="Opsional">
              <FileDrop files={files} onFiles={setFiles} hint="Foto atau PDF, maks. 5 MB" />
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

const slot = (
  title: string,
  tone: "blue" | "teal" | "amber" | "violet" | "pink" | "green" | "orange" | "muted",
) => ({ title, tone });

const WEEK_SLOTS = [
  [
    slot("PAI", "green"),
    slot("MTK", "blue"),
    slot("B. Indo", "amber"),
    slot("IPAS", "teal"),
    slot("PPKn", "violet"),
  ],
  [
    slot("MTK", "blue"),
    slot("B. Indo", "amber"),
    slot("PJOK", "orange"),
    slot("MTK", "blue"),
    slot("PAI", "green"),
  ],
  [
    slot("Istirahat", "muted"),
    slot("Istirahat", "muted"),
    slot("Istirahat", "muted"),
    slot("Istirahat", "muted"),
    slot("Istirahat", "muted"),
  ],
  [
    slot("IPAS", "teal"),
    slot("B. Sunda", "pink"),
    slot("B. Indo", "amber"),
    slot("SBdP", "pink"),
    slot("Pramuka", "orange"),
  ],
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
      <Block>
        <Card>
          <CardHeader icon={CALENDAR_ICON} title="Kelas 5B" description={m.family_semester()} />
          <div className="px-3 pb-3">
            <WeekGrid
              days={["Sen", "Sel", "Rab", "Kam", "Jum"]}
              today={0}
              now={[1, 0]}
              periods={[
                { time: "07.00" },
                { time: "08.10" },
                { time: "09.20", break: true },
                { time: "09.40" },
              ]}
              slots={WEEK_SLOTS}
            />
          </div>
        </Card>
      </Block>
      <Block>
        <Notice title="Besok bawa baju olahraga." />
      </Block>
    </Page>
  );
}

const OTHER_ANNOUNCEMENTS = [
  {
    title: "Libur Maulid Nabi",
    when: "Kemarin",
    body: "Kamis, 12 Nov sekolah libur. Kegiatan belajar kembali Jumat.",
  },
  {
    title: "Jadwal STS ganjil",
    when: "6 Nov",
    body: "STS kelas 4–6 berlangsung 16–20 Nov. Kisi-kisi ada di menu Ujian anak.",
  },
] as const;

export function FamilyAnnouncementsPage() {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_announcements()} />;
  }
  return <FamilyAnnouncementsView />;
}

export function FamilyAnnouncementsView() {
  const [rsvp, setRsvp] = useState<string | null>(null);

  return (
    <Page>
      <PageHeader title={m.nav_announcements()} />
      <Block className="flex flex-col gap-3">
        <Card>
          <CardHeader
            icon={MEGAPHONE_ICON}
            title="Pengambilan rapor tengah semester"
            description="Dari sekolah · Senin 07.00"
          />
          <CardBody>
            <p className="text-sm">
              Rapor tengah semester dibagikan Sabtu, 21 Nov pukul 08.00–11.00 di kelas
              masing-masing.
            </p>
          </CardBody>
          <CardFooter actions>
            {rsvp ? (
              <StatusWord>{rsvp}</StatusWord>
            ) : (
              <>
                <Button variant="primary" onClick={() => setRsvp("Hadir")}>
                  {m.family_rsvp_yes()}
                </Button>
                <Button variant="ghost" onClick={() => setRsvp("Tidak bisa")}>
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
