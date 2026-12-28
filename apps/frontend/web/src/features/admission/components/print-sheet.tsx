import type { Intake } from "@cendekia/api-client/admission";
import { Button } from "@cendekia/ui/components/button";
import { PrinterIcon } from "@phosphor-icons/react";
import { type ComponentProps, type ReactNode, useState } from "react";

import { Letterhead, Paper, PrintJob } from "~/components/documents/paper";
import { speaking } from "~/lib/page-language";

export type School = ComponentProps<typeof Letterhead>;

type Sheet = {
  title: string;
  facts: readonly { label: string; value: string }[];
  body: ReactNode;
};

/** A button that prints one A4 sheet: the school's heading, what it is about, and the rest, in the language of the wave. */
export function PrintSheet({
  label,
  school,
  language,
  sheet,
}: {
  label: string;
  /** The button waits for the heading. */
  school: School | undefined;
  language: Intake["language"];
  /** Without it there is nothing to print yet. */
  sheet: (() => Sheet) | undefined;
}) {
  const [printing, print] = useState(false);
  return (
    <>
      <Button disabled={!school || !sheet} onClick={() => print(true)}>
        <PrinterIcon aria-hidden />
        {label}
      </Button>
      {printing && school && sheet && (
        <PrintJob onDone={() => print(false)}>
          <Printed school={school} {...speaking(language, sheet)} />
        </PrintJob>
      )}
    </>
  );
}

const Printed = ({ school, title, facts, body }: Sheet & { school: School }) => (
  <Paper>
    <Letterhead {...school} />
    <h1 className="mt-6 text-center font-bold uppercase">{title}</h1>
    <dl className="mt-5 grid grid-cols-[45mm_1fr] gap-y-1.5">
      {facts.map((fact) => (
        <div key={fact.label} className="contents">
          <dt>{fact.label}</dt>
          <dd className="font-bold">{fact.value}</dd>
        </div>
      ))}
    </dl>
    {body}
  </Paper>
);
