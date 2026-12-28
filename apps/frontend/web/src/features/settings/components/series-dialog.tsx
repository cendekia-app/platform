import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useRef, useState } from "react";

import { errorMessage, FormError, problemCode } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";

import { resetText, sampleNumber, toFormat, toWords } from "../model/number-format";
import { jakartaToday } from "../model/policy-text";
import type { NumberSeries, NumberSeriesUpdate } from "../model/settings-repository";

const inserts = [
  { word: "{urut:4}", label: m.settings_series_sequence },
  { word: "{tahun}", label: m.settings_series_year },
  { word: "{bulan}", label: m.settings_series_month },
  { word: "{romawi}", label: m.settings_series_roman },
];
const resets = (["yearly", "monthly", "never"] as const).map((value) => ({
  value,
  label: resetText[value](),
}));

/** Only what differs is sent: a used series refuses its period and its start, and both may stay as they are. */
function changeOf(series: NumberSeries, next: Required<NumberSeriesUpdate>): NumberSeriesUpdate {
  return {
    ...(next.resetPeriod !== series.resetPeriod && { resetPeriod: next.resetPeriod }),
    ...(next.startAt !== series.startAt && { startAt: next.startAt }),
    format: next.format,
  };
}

/** The format of one document, with an example that follows every letter (0010 UX-005). */
export function SeriesDialog({
  series,
  send,
  onSaved,
  onClose,
}: {
  series: NumberSeries;
  send: (change: NumberSeriesUpdate) => Promise<NumberSeries>;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [text, setText] = useState(() => toWords(series.format));
  const [resetPeriod, setReset] = useState(series.resetPeriod);
  const [start, setStart] = useState(String(series.startAt));
  const [refused, setRefused] = useState<string>();
  const input = useRef<HTMLInputElement>(null);
  const format = toFormat(text);
  const sample = sampleNumber(format, Number(start) || 1, jakartaToday());

  const save = async () => {
    setRefused(undefined);
    try {
      return await send(changeOf(series, { format, resetPeriod, startAt: Number(start) }));
    } catch (error) {
      if (problemCode(error) !== "invalid-number-format") throw error;
      setRefused(toWords(errorMessage(error)));
      // The reason stands under the field, so the foot of the form stays quiet.
      throw new FormError("");
    }
  };
  return (
    <FormDialog
      title={m.settings_series_edit({ document: series.title })}
      submit={m.settings_series_save()}
      send={save}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => {
        const write = (next: string) => {
          setText(next);
          setRefused(undefined);
          changed();
        };
        const insert = (word: string) => {
          const at = input.current?.selectionStart ?? text.length;
          const end = input.current?.selectionEnd ?? at;
          write(text.slice(0, at) + word + text.slice(end));
          input.current?.focus();
        };
        return (
          <>
            <div className="flex flex-col gap-2">
              <Field
                label={m.settings_format()}
                hint={m.settings_series_hint()}
                error={errors["format"] ?? refused}
              >
                <Input
                  ref={input}
                  name="format"
                  required
                  minLength={6}
                  maxLength={60}
                  autoCapitalize="characters"
                  spellCheck={false}
                  value={text}
                  onChange={(event) => write(event.target.value)}
                />
              </Field>
              <fieldset
                aria-label={m.settings_series_insert()}
                className="flex flex-wrap gap-2"
              >
                {inserts.map(({ word, label }) => (
                  <Button key={word} size="xs" onClick={() => insert(word)}>
                    {label()}
                  </Button>
                ))}
              </fieldset>
            </div>
            <output className="rounded-md bg-subtle px-3 py-2.5 text-sm font-medium wrap-anywhere tabular">
              {m.settings_sample({ number: sample ?? "–" })}
            </output>
            <Field label={m.settings_series_restart()}>
              <Select
                options={resets}
                value={resetPeriod}
                onValueChange={(value) => {
                  setReset(value as NumberSeries["resetPeriod"]);
                  changed();
                }}
              />
            </Field>
            <Field
              label={m.settings_series_start()}
              hint={m.settings_series_start_hint()}
              error={errors["start"]}
            >
              <Input
                name="start"
                inputMode="numeric"
                required
                pattern="[1-9][0-9]{0,8}"
                value={start}
                onChange={(event) => setStart(event.target.value)}
              />
            </Field>
          </>
        );
      }}
    </FormDialog>
  );
}
