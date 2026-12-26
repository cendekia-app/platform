import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { Segmented } from "@cendekia/ui/components/segmented";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Textarea } from "@cendekia/ui/components/textarea";
import { CheckIcon } from "@heroicons/react/20/solid";
import { useState } from "react";
import { toast } from "sonner";

/** Synthetic roster for activity attendance. */
export const ROSTER = [
  "Raka Pratama",
  "Ayu Lestari",
  "Gilang Permana",
  "Putri Maharani",
  "Nabil Hakim",
  "Citra Dewi",
  "Rizky Maulana",
  "Salma Azzahra",
  "Fikri Ramdani",
  "Intan Permata",
  "Yoga Saputra",
  "Keisha Aulia",
];

type ScoreValue = "1" | "2" | "3" | "4";
const SCORE_OPTIONS = (["1", "2", "3", "4"] as const).map((v) => ({ value: v, label: v }));

/**
 * Ticking who came (`presence`) or scoring a rubric 1-4 (`score`). Hands the computed percentage or
 * average back to the caller through `onSave`.
 */
export function ChecklistSheet({
  open,
  onOpenChange,
  title,
  items,
  mode,
  onSave,
}: {
  open: boolean;
  onOpenChange: (o: boolean) => void;
  title: string;
  items: string[];
  mode: "presence" | "score";
  /** Presence: share present (0-100). Score: average on 1-4. */
  onSave: (value: number) => Promise<void> | void;
}) {
  const [ticks, setTicks] = useState<Record<string, boolean>>(() =>
    Object.fromEntries(items.map((i) => [i, true])),
  );
  const [scores, setScores] = useState<Record<string, ScoreValue>>({});
  const [pending, setPending] = useState(false);
  const [prevOpen, setPrevOpen] = useState(open);
  const [prevItems, setPrevItems] = useState(items);

  if (open !== prevOpen || items !== prevItems) {
    setPrevOpen(open);
    setPrevItems(items);
    if (open) {
      setTicks(Object.fromEntries(items.map((i) => [i, true])));
      setScores({});
    }
  }

  const present = items.filter((i) => ticks[i]).length;
  const scored = items.filter((i) => scores[i]).length;
  const ready = items.length > 0 && (mode === "presence" || scored === items.length);

  const save = async () => {
    if (!ready || pending) return;
    setPending(true);
    try {
      const value =
        mode === "presence"
          ? Math.round((present / items.length) * 100)
          : items.reduce((s, i) => s + Number(scores[i]), 0) / items.length;
      await onSave(value);
      toast.success(
        mode === "presence" ? `${present} dari ${items.length} hadir` : "Instrumen tersimpan",
      );
      onOpenChange(false);
    } catch {
      toast.error(`${title} belum tersimpan`, {
        description: "Periksa koneksi lalu coba lagi.",
      });
    } finally {
      setPending(false);
    }
  };

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
          <SheetDescription>
            {mode === "presence"
              ? `${present} dari ${items.length} hadir`
              : `${scored} dari ${items.length} butir dinilai`}
          </SheetDescription>
        </SheetHeader>
        <SheetBody className="p-0">
          <ul className="flex flex-col divide-y divide-border px-5 py-2">
            {items.map((item) => (
              <li key={item} className="flex min-h-12 items-center gap-3 py-2">
                <span className="min-w-0 flex-1 text-sm">{item}</span>
                {mode === "presence" ? (
                  <Checkbox
                    checked={!!ticks[item]}
                    aria-label={`${item} hadir`}
                    onCheckedChange={(v) => setTicks((t) => ({ ...t, [item]: v === true }))}
                  />
                ) : (
                  <Segmented
                    size="xs"
                    label={item}
                    value={scores[item] ?? ("" as ScoreValue)}
                    onChange={(v) => setScores((s) => ({ ...s, [item]: v }))}
                    options={SCORE_OPTIONS}
                  />
                )}
              </li>
            ))}
          </ul>
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" disabled={pending} onClick={() => onOpenChange(false)}>
            Batal
          </Button>
          <Button
            variant="primary"
            className="sm:ml-auto"
            disabled={!ready}
            loading={pending}
            onClick={() => {
              void save();
            }}
          >
            <CheckIcon aria-hidden />
            Simpan
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

/** Handing in work (a task, a practice set): an answer, files, then "Kirim jawaban". */
export function SubmitSheet({
  open,
  onOpenChange,
  title,
  onSave,
}: {
  open: boolean;
  onOpenChange: (o: boolean) => void;
  title: string;
  onSave: (payload?: { text: string; files: File[] }) => Promise<void> | void;
}) {
  const [text, setText] = useState("");
  const [files, setFiles] = useState<File[]>([]);
  const [pending, setPending] = useState(false);

  const save = async () => {
    if ((!text.trim() && !files.length) || pending) return;
    setPending(true);
    try {
      await onSave({ text, files });
      toast.success("Terkirim ke guru", { description: title });
      onOpenChange(false);
      setText("");
      setFiles([]);
    } catch {
      toast.error(`${title} belum terkirim`, {
        description: "Periksa koneksi lalu coba lagi.",
      });
    } finally {
      setPending(false);
    }
  };

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-4 p-5">
          <Field label="Jawaban">
            <Textarea value={text} onChange={(e) => setText(e.target.value)} rows={6} />
          </Field>
          <Field label="Berkas" hint="Opsional">
            <FileDrop files={files} onFiles={setFiles} hint="Foto, PDF, atau dokumen, maks. 5 MB" />
          </Field>
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" disabled={pending} onClick={() => onOpenChange(false)}>
            Batal
          </Button>
          <Button
            variant="primary"
            className="sm:ml-auto"
            disabled={!text.trim() && !files.length}
            loading={pending}
            onClick={() => {
              void save();
            }}
          >
            Kirim jawaban
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

const RUBRIC = [
  "Membuka pelajaran dengan tujuan yang jelas",
  "Menguasai materi",
  "Melibatkan semua murid",
  "Memakai media atau alat peraga",
  "Menilai pemahaman di akhir",
  "Mengelola waktu dan kelas",
];

/** A teacher's next observation: opens the 1-4 rubric, then shows the average where the button was. */
export function RubricButton({ who, label = "Instrumen" }: { who: string; label?: string }) {
  const [open, setOpen] = useState(false);
  const [score, setScore] = useState<number | null>(null);
  if (score !== null) {
    return (
      <Badge tone="success">
        Skor {score.toLocaleString("id-ID", { maximumFractionDigits: 1 })}
      </Badge>
    );
  }
  return (
    <>
      <Button size="xs" onClick={() => setOpen(true)}>
        {label}
      </Button>
      <ChecklistSheet
        open={open}
        onOpenChange={setOpen}
        title={`Instrumen ${who}`}
        items={RUBRIC}
        mode="score"
        onSave={setScore}
      />
    </>
  );
}

/** Taking attendance for an activity: opens the roster, then reports the share present to the page. */
export function PresenceButton({
  title,
  onSave,
  label = "Isi presensi",
  variant,
}: {
  title: string;
  onSave: (pct: number) => Promise<void> | void;
  label?: string;
  variant?: "ghost";
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button size="xs" variant={variant} onClick={() => setOpen(true)}>
        {label}
      </Button>
      <ChecklistSheet
        open={open}
        onOpenChange={setOpen}
        title={`Presensi ${title}`}
        items={ROSTER}
        mode="presence"
        onSave={onSave}
      />
    </>
  );
}
