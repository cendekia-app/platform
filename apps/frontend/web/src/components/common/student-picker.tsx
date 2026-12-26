import { Avatar } from "@cendekia/ui/components/avatar";
import {
  Command,
  CommandEmpty,
  CommandInput,
  CommandItem,
  CommandList,
} from "@cendekia/ui/components/command";
import { Popover, PopoverContent, PopoverTrigger } from "@cendekia/ui/components/popover";
import { Select } from "@cendekia/ui/components/select";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckIcon, ChevronUpDownIcon } from "@heroicons/react/16/solid";
import { useMemo, useState } from "react";

export type PickerStudent = {
  id: string;
  name: string;
  nis: string;
  nisn?: string;
  className: string;
  unitId?: string;
};

export type PickerUnit = { id: string; label: string };
export type PickerClassGroup = { unitId?: string; grade: string; name: string };

const EMPTY_CLASS_GROUPS: PickerClassGroup[] = [];
const EMPTY_UNITS: PickerUnit[] = [];

const TRIGGER =
  "flex h-9 w-full items-center gap-2 rounded-sm bg-card px-3 text-left text-sm text-foreground shadow-control outline-none transition-shadow focus-visible:shadow-focus disabled:cursor-not-allowed disabled:opacity-60";

type GradeBranch = { grade: string; rombels: string[] };

function buildClassTree(
  classGroups: PickerClassGroup[],
  students: PickerStudent[],
  unitId: string,
  only?: string[],
): GradeBranch[] {
  const onlySet = only ? new Set(only) : null;
  const byGrade = new Map<string, Set<string>>();

  const source =
    classGroups.length > 0
      ? classGroups
      : students.map((s) => ({
          unitId: s.unitId,
          grade: s.className.match(/^\d+|[A-Za-z]+/)?.[0] ?? "Kelas",
          name: s.className,
        }));

  for (const g of source) {
    if (unitId && g.unitId && g.unitId !== unitId) continue;
    if (onlySet && !onlySet.has(g.name)) continue;
    let set = byGrade.get(g.grade);
    if (!set) {
      set = new Set<string>();
      byGrade.set(g.grade, set);
    }
    set.add(g.name);
  }

  return [...byGrade.entries()]
    .map(([grade, names]) => ({
      grade,
      rombels: [...names].toSorted((a, b) => a.localeCompare(b, "id", { numeric: true })),
    }))
    .toSorted((a, b) => a.grade.localeCompare(b.grade, "id", { numeric: true }));
}

function gradeOfStudent(
  student: PickerStudent | undefined,
  classGroups: PickerClassGroup[],
  tree: GradeBranch[],
): string {
  if (!student) return tree.length === 1 ? tree[0]!.grade : "";
  return (
    classGroups.find((r) => r.name === student.className)?.grade ??
    tree.find((t) => t.rombels.includes(student.className))?.grade ??
    ""
  );
}

function initialRombel(student: PickerStudent | undefined, tree: GradeBranch[]): string {
  if (student) return student.className;
  if (tree.length === 1 && tree[0]!.rombels.length === 1) return tree[0]!.rombels[0]!;
  return "";
}

/**
 * Cascading pupil picker: optional unit selector, tingkat (grade), rombel (class group), then
 * searchable name list inside that rombel. Avoids flat dropdowns of hundreds of pupils.
 */
export function StudentPicker({
  students,
  classGroups = EMPTY_CLASS_GROUPS,
  units = EMPTY_UNITS,
  value,
  onChange,
  label = "Murid",
  only,
  disabled,
  className,
}: {
  students: PickerStudent[];
  classGroups?: PickerClassGroup[];
  units?: PickerUnit[];
  value?: string;
  onChange: (id: string, student: PickerStudent) => void;
  label?: string;
  /** Narrows the choice to these rombels (a homeroom teacher's own class). */
  only?: string[];
  disabled?: boolean;
  className?: string;
}) {
  const chosen = useMemo(
    () => (value ? students.find((s) => s.id === value) : undefined),
    [students, value],
  );
  const [unit, setUnit] = useState(() => chosen?.unitId ?? units[0]?.id ?? "");
  const tree = useMemo(
    () => buildClassTree(classGroups, students, unit, only),
    [classGroups, students, unit, only],
  );

  const [grade, setGrade] = useState(() => gradeOfStudent(chosen, classGroups, tree));
  const [rombel, setRombel] = useState(() => initialRombel(chosen, tree));
  const [open, setOpen] = useState(false);

  const [prevValue, setPrevValue] = useState(value);
  if (value !== prevValue) {
    setPrevValue(value);
    if (chosen) {
      if (chosen.unitId && chosen.unitId !== unit) setUnit(chosen.unitId);
      const nextGrade = gradeOfStudent(chosen, classGroups, tree);
      if (nextGrade && nextGrade !== grade) setGrade(nextGrade);
      if (chosen.className !== rombel) setRombel(chosen.className);
    }
  }

  const pupils = useMemo(
    () =>
      students
        .filter((s) => (!unit || !s.unitId || s.unitId === unit) && s.className === rombel)
        .toSorted((a, b) => a.name.localeCompare(b.name, "id")),
    [students, unit, rombel],
  );

  const rombelOptions = tree.find((t) => t.grade === grade)?.rombels ?? [];

  return (
    <div className={cn("flex flex-col gap-2", className)}>
      <PickerSelects
        units={units}
        only={only}
        unit={unit}
        grade={grade}
        rombel={rombel}
        tree={tree}
        rombelOptions={rombelOptions}
        disabled={disabled}
        onUnit={(v) => {
          setUnit(v);
          setGrade("");
          setRombel("");
        }}
        onGrade={(v) => {
          setGrade(v);
          setRombel("");
        }}
        onRombel={setRombel}
      />
      <PickerDropdown
        open={open}
        onOpenChange={setOpen}
        disabled={disabled}
        label={label}
        rombel={rombel}
        chosen={chosen}
        value={value}
        pupils={pupils}
        onChange={onChange}
      />
    </div>
  );
}

function PickerSelects({
  units,
  only,
  unit,
  grade,
  rombel,
  tree,
  rombelOptions,
  disabled,
  onUnit,
  onGrade,
  onRombel,
}: {
  units: PickerUnit[];
  only?: string[];
  unit: string;
  grade: string;
  rombel: string;
  tree: GradeBranch[];
  rombelOptions: string[];
  disabled?: boolean;
  onUnit: (v: string) => void;
  onGrade: (v: string) => void;
  onRombel: (v: string) => void;
}) {
  const showUnits = units.length > 1 && !only;
  return (
    <div className={cn("grid gap-2", showUnits ? "grid-cols-3" : "grid-cols-2")}>
      {showUnits && (
        <Select
          aria-label="Lembaga"
          value={unit}
          disabled={disabled}
          onValueChange={onUnit}
          options={units.map((u) => ({ value: u.id, label: u.label }))}
        />
      )}
      <Select
        aria-label="Tingkat"
        placeholder="Tingkat"
        value={grade || undefined}
        disabled={disabled}
        onValueChange={onGrade}
        options={tree.map((t) => ({ value: t.grade, label: t.grade }))}
      />
      {grade ? (
        <Select
          aria-label="Rombel"
          placeholder="Rombel"
          value={rombel || undefined}
          disabled={disabled}
          onValueChange={onRombel}
          options={rombelOptions.map((r) => ({ value: r, label: r }))}
        />
      ) : (
        <button type="button" disabled className={TRIGGER} aria-label="Rombel">
          <span className="min-w-0 flex-1 truncate text-faint-foreground">Rombel</span>
          <ChevronUpDownIcon className="size-4 text-faint-foreground" aria-hidden />
        </button>
      )}
    </div>
  );
}

function PickerDropdown({
  open,
  onOpenChange,
  disabled,
  label,
  rombel,
  chosen,
  value,
  pupils,
  onChange,
}: {
  open: boolean;
  onOpenChange: (o: boolean) => void;
  disabled?: boolean;
  label: string;
  rombel: string;
  chosen?: PickerStudent;
  value?: string;
  pupils: PickerStudent[];
  onChange: (id: string, student: PickerStudent) => void;
}) {
  return (
    <Popover open={open} onOpenChange={onOpenChange}>
      <PopoverTrigger asChild>
        <button type="button" disabled={disabled || !rombel} aria-label={label} className={TRIGGER}>
          {chosen && chosen.className === rombel ? (
            <>
              <Avatar name={chosen.name} size="sm" />
              <span className="min-w-0 flex-1 truncate">{chosen.name}</span>
              <span className="text-xs text-faint-foreground tabular">{chosen.nis}</span>
            </>
          ) : (
            <span className="min-w-0 flex-1 truncate text-faint-foreground">
              {rombel ? `Pilih nama di ${rombel}` : "Pilih tingkat dan rombel dulu"}
            </span>
          )}
          <ChevronUpDownIcon className="size-4 shrink-0 text-faint-foreground" aria-hidden />
        </button>
      </PopoverTrigger>
      <PopoverContent
        align="start"
        sideOffset={6}
        className="w-(--radix-popover-trigger-width) min-w-64 p-0"
      >
        <Command label={`Murid ${rombel}`}>
          <CommandInput placeholder={`Cari di ${pupils.length} murid ${rombel}`} />
          <CommandList className="max-h-64">
            <CommandEmpty>Tidak ada nama yang cocok.</CommandEmpty>
            {pupils.map((s) => (
              <CommandItem
                key={s.id}
                value={`${s.name} ${s.nis} ${s.nisn ?? ""}`}
                onSelect={() => {
                  onChange(s.id, s);
                  onOpenChange(false);
                }}
              >
                <Avatar name={s.name} size="sm" />
                <span className="min-w-0 flex-1 truncate">{s.name}</span>
                <span className="text-xs text-faint-foreground tabular">{s.nis}</span>
                {s.id === value && <CheckIcon className="size-4 text-primary" aria-hidden />}
              </CommandItem>
            ))}
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
  );
}
