import { Button } from "@cendekia/ui/components/button";
import { PrinterIcon } from "@phosphor-icons/react";
import { type ComponentProps, type ReactNode, useState } from "react";

import { Letterhead, Paper, PrintJob } from "~/components/documents/paper";

export type School = ComponentProps<typeof Letterhead>;

/** A button that prints one A4 sheet about a child: the school's heading, who it is about, and the rest. */
export function PrintSheet({
  label,
  title,
  school,
  facts,
  children,
}: {
  label: string;
  title: string;
  school: School;
  facts: readonly { label: string; value: string }[];
  children: ReactNode;
}) {
  const [printing, print] = useState(false);
  return (
    <>
      <Button onClick={() => print(true)}>
        <PrinterIcon aria-hidden />
        {label}
      </Button>
      {printing && (
        <PrintJob onDone={() => print(false)}>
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
            {children}
          </Paper>
        </PrintJob>
      )}
    </>
  );
}
