import type { Graduation } from "@cendekia/api-client/administration";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { CaretLeftIcon, CaretRightIcon, PrinterIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { PaperPreview, PrintJob } from "~/components/documents/paper";

import { graduatesOf } from "../model/graduation";
import { DecisionPaper, GraduateLetterPaper, TranscriptPaper } from "./graduation-papers";

type Kind = "decision" | "letter" | "transcript";
const kinds: Record<Kind, () => string> = {
  decision: m.ofc_kind_sk,
  letter: m.ofc_kind_skl,
  transcript: m.ofc_kind_transcript,
};
const kindOf = (value: string) => (Object.keys(kinds) as Kind[]).find((kind) => kind === value);

/** The decision, the graduation letters and the transcripts as they print. */
export function DocumentsCard({ g }: { g: Graduation }) {
  const [kind, show] = useState<Kind>("decision");
  const [pupil, open] = useState("");
  const [printing, print] = useState<"one" | "all">();
  const graduates = graduatesOf(g);
  const index = Math.max(
    0,
    graduates.findIndex((one) => one.pupil.id === pupil),
  );
  const shown = graduates[index];
  if (!shown)
    return (
      <Card>
        <EmptyState title={m.ofc_documents_empty()} description={m.ofc_documents_empty_hint()} />
      </Card>
    );
  const issued = g.state === "issued";
  const Paper = kind === "transcript" ? TranscriptPaper : GraduateLetterPaper;
  const isDraft = (one: typeof shown) => !issued || (kind === "transcript" && !one.diplomaNumber);
  // Drafts never print among final transcripts, because the word over the sheet would cover them all.
  const ready = graduates.filter((one) => !isDraft(one));
  const all = ready.length ? ready : graduates;
  const waiting = graduates.length - all.length;
  const sheets = printing === "one" ? [shown] : all;
  const go = (to: number) => {
    const next = graduates[to];
    if (next) open(next.pupil.id);
  };
  const single = kind === "decision";
  return (
    <Card>
      <div className="flex flex-wrap items-center gap-2 border-b px-4 py-3">
        <Select
          aria-label={m.ofc_document()}
          className="max-sm:w-full sm:w-60"
          value={kind}
          onValueChange={(value) => show(kindOf(value) ?? "decision")}
          options={Object.entries(kinds).map(([value, label]) => ({ value, label: label() }))}
        />
        {!single && (
          <div className="flex min-w-0 flex-1 gap-2 max-sm:basis-full">
            <Button
              size="icon"
              aria-label={m.rep_previous()}
              disabled={index === 0}
              onClick={() => go(index - 1)}
            >
              <CaretLeftIcon aria-hidden />
            </Button>
            <div className="min-w-0 flex-1 sm:max-w-72">
              <SearchSelect
                aria-label={m.aff_pupil()}
                value={shown.pupil.id}
                onValueChange={open}
                options={graduates.map((one) => ({
                  value: one.pupil.id,
                  label: one.pupil.name,
                  hint: one.pupil.className,
                }))}
              />
            </div>
            <Button
              size="icon"
              aria-label={m.rep_next()}
              disabled={index === graduates.length - 1}
              onClick={() => go(index + 1)}
            >
              <CaretRightIcon aria-hidden />
            </Button>
          </div>
        )}
        <div className="flex gap-2 max-sm:w-full max-sm:*:flex-1 sm:ml-auto">
          {!single && (
            <Button onClick={() => print("all")}>
              {m.rep_print_all({ count: formatNumber(all.length) })}
            </Button>
          )}
          <Button variant={issued ? "primary" : "secondary"} onClick={() => print("one")}>
            <PrinterIcon aria-hidden />
            {m.ofc_print()}
          </Button>
        </div>
        {!single && issued && waiting > 0 && (
          <p className="basis-full text-sm text-muted-foreground">
            {m.ofc_transcripts_waiting({ count: formatNumber(waiting) })}
          </p>
        )}
        {kind === "transcript" && issued && !ready.length && (
          <p className="basis-full text-sm text-muted-foreground">{m.ofc_transcripts_draft()}</p>
        )}
      </div>
      <div className="flex flex-col gap-4 bg-muted p-3 sm:p-6">
        <PaperPreview draft={single ? !issued : isDraft(shown)}>
          {single ? <DecisionPaper g={g} /> : <Paper g={g} one={shown} />}
        </PaperPreview>
      </div>
      {printing && (
        <PrintJob draft={single ? !issued : sheets.some(isDraft)} onDone={() => print(undefined)}>
          {single ? (
            <DecisionPaper g={g} />
          ) : (
            sheets.map((one) => <Paper key={one.pupil.id} g={g} one={one} />)
          )}
        </PrintJob>
      )}
    </Card>
  );
}
