import type { JuzSpan } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";

import { surahs } from "~/lib/mushaf";

import { type Passage, startWith, type Typed, versesOf, wholeSurahs } from "../model/passage";

const surahOptions = surahs.map(({ number, name }) => ({
  value: String(number),
  label: name,
  hint: formatNumber(number),
}));

/** From which verse to which verse. */
export function PassageFields({
  value,
  onChange,
  juz,
  whole,
  errors,
}: {
  value: Passage;
  onChange: (value: Passage) => void;
  /** Offers a whole juz in one choice, where one is commonly recited. */
  juz?: readonly JuzSpan[];
  /** Expects whole surahs, so choosing one fills in its last verse. */
  whole?: boolean;
  errors: Readonly<Record<string, string>>;
}) {
  return (
    <>
      {juz && (
        <Field label={m.thf_whole_juz()}>
          <Select
            value={wholeJuz(value, juz)}
            placeholder={m.thf_whole_juz_pick()}
            onValueChange={(picked) => {
              const span = juz.find((one) => String(one.juz) === picked);
              if (span) onChange({ first: span.first, last: span.last });
            }}
            options={juz.map((span) => ({
              value: String(span.juz),
              label: m.hafalan_juz_number({ number: formatNumber(span.juz) }),
            }))}
          />
        </Field>
      )}
      <End
        label={m.thf_from()}
        name="first"
        value={value.first}
        error={errors.first}
        onSurah={(surah) => onChange(whole ? wholeSurahs(surah, surah) : startWith(surah))}
        onAyah={(ayah) => onChange({ ...value, first: { ...value.first, ayah } })}
      />
      <End
        label={m.thf_to()}
        name="last"
        value={value.last}
        error={errors.last}
        onSurah={(surah) =>
          onChange({ ...value, last: { surah, ayah: whole ? versesOf(surah) : undefined } })
        }
        onAyah={(ayah) => onChange({ ...value, last: { ...value.last, ayah } })}
      />
    </>
  );
}

const same = (a: Typed, b: Typed) => a.surah === b.surah && a.ayah === b.ayah;

/** The juz the passage covers exactly, so the choice clears itself once a verse is changed. */
function wholeJuz({ first, last }: Passage, juz: readonly JuzSpan[]): string {
  const span = juz.find((one) => same(one.first, first) && same(one.last, last));
  return span ? String(span.juz) : "";
}

function End({
  label,
  name,
  value,
  error,
  onSurah,
  onAyah,
}: {
  label: string;
  name: string;
  value: Typed;
  error?: string;
  onSurah: (surah: number) => void;
  onAyah: (ayah: number | undefined) => void;
}) {
  const verses = versesOf(value.surah);
  return (
    <div className="grid grid-cols-[minmax(0,1fr)_6.5rem] items-start gap-3">
      <Field label={label}>
        <SearchSelect
          value={String(value.surah)}
          onValueChange={(surah) => onSurah(Number(surah))}
          options={surahOptions}
        />
      </Field>
      <Field label={m.thf_ayah()} error={error}>
        <Input
          name={name}
          type="number"
          inputMode="numeric"
          min={1}
          max={verses}
          required
          title={m.thf_ayah_max({ count: formatNumber(verses) })}
          value={value.ayah ?? ""}
          onChange={({ target }) => onAyah(target.value === "" ? undefined : Number(target.value))}
        />
      </Field>
    </div>
  );
}
