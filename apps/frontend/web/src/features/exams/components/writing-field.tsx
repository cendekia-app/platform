import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Popover, PopoverContent, PopoverTrigger } from "@cendekia/ui/components/popover";
import { Textarea } from "@cendekia/ui/components/textarea";
import {
  DivideIcon,
  RadicalIcon,
  TableIcon,
  TextBolderIcon,
  TextItalicIcon,
  TextUnderlineIcon,
} from "@phosphor-icons/react";
import { type ReactNode, useRef, useState } from "react";

import { Words } from "~/components/questions/words";
import { isRich } from "~/lib/rich-text";

import { insert, type Insert } from "../model/writing";

const tools: { label: () => string; icon: ReactNode; put: Insert }[] = [
  {
    label: m.exm_bold,
    icon: <TextBolderIcon />,
    put: { before: "**", hold: m.exm_word, after: "**" },
  },
  {
    label: m.exm_italic,
    icon: <TextItalicIcon />,
    put: { before: "_", hold: m.exm_word, after: "_" },
  },
  {
    label: m.exm_underline,
    icon: <TextUnderlineIcon />,
    put: { before: "__", hold: m.exm_word, after: "__" },
  },
  {
    label: m.exm_fraction,
    icon: <DivideIcon />,
    put: { formula: true, before: "\\frac{", hold: () => "1", after: "}{2}" },
  },
  {
    label: m.exm_power,
    icon: "x²",
    put: { formula: true, before: "x^{", hold: () => "2", after: "}" },
  },
  {
    label: m.exm_root,
    icon: <RadicalIcon />,
    put: { formula: true, before: "\\sqrt{", hold: () => "2", after: "}" },
  },
  {
    label: m.exm_table,
    icon: <TableIcon />,
    put: { line: true, before: "", hold: m.exm_table_start, after: "\n1\t2\n3\t4\n" },
  },
];

const symbols = Array.from("×÷±≤≥≠≈·°∠△∥⊥√∞παβθΔ→⇒⇌∈∉⊂∪∩∅½¼¾²³");

/** A text of a question: typed or pasted, with buttons for who does not know the marks, and shown as pupils read it. */
export function WritingField({
  name,
  start = "",
  max,
  required,
  children,
}: {
  name: string;
  start?: string;
  max: number;
  required?: boolean;
  /** More tools, such as a picture. */
  children?: ReactNode;
}) {
  const [text, setText] = useState(start);
  const field = useRef<HTMLTextAreaElement>(null);
  function put(what: Insert) {
    const area = field.current;
    if (!area) return;
    const next = insert(text, area.selectionStart, area.selectionEnd, what);
    if (next.text.length > max) return;
    // Through the browser, so that Ctrl+Z takes it back.
    area.focus();
    area.setSelectionRange(next.from, next.to);
    if (!document.execCommand("insertText", false, next.put)) setText(next.text);
    requestAnimationFrame(() => area.setSelectionRange(...next.select));
  }
  return (
    <div className="flex flex-col gap-2">
      <div
        role="toolbar"
        aria-label={m.exm_tools()}
        className="-mx-1 flex flex-wrap items-center gap-0.5"
      >
        {tools.map(({ label, icon, put: what }) => (
          <Button
            key={label()}
            type="button"
            variant="ghost"
            size="icon"
            aria-label={label()}
            title={label()}
            onClick={() => put(what)}
          >
            {icon}
          </Button>
        ))}
        <Popover>
          <PopoverTrigger asChild>
            <Button
              type="button"
              variant="ghost"
              size="icon"
              aria-label={m.exm_symbols()}
              title={m.exm_symbols()}
            >
              Ω
            </Button>
          </PopoverTrigger>
          <PopoverContent className="grid w-72 grid-cols-7 gap-1">
            {symbols.map((symbol) => (
              <Button
                key={symbol}
                type="button"
                variant="ghost"
                size="icon"
                onClick={() => put({ before: symbol, hold: () => "", after: "" })}
              >
                {symbol}
              </Button>
            ))}
          </PopoverContent>
        </Popover>
        {children}
      </div>
      <Textarea
        ref={field}
        name={name}
        dir="auto"
        required={required}
        maxLength={max}
        value={text}
        onChange={(event) => setText(event.target.value)}
      />
      {isRich(text) && (
        <section aria-label={m.exm_preview()} className="rounded-md bg-subtle px-3 py-2.5">
          <p className="mb-1 text-xs text-muted-foreground">{m.exm_preview()}</p>
          <Words text={text} />
        </section>
      )}
    </div>
  );
}
