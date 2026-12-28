/* oxlint-disable shadcn/no-unknown-classes -- these pages use the plain stylesheet situs.css; Tailwind does not run in this app */
import type { ReactNode } from "react";

type Block = { kind: "heading" | "text" | "list"; lines: string[] };

/** Reads the plain text of the office: `## ` starts a heading, `- ` an entry of a list, an empty line a new paragraph. */
function blocksOf(text: string): Block[] {
  const blocks: Block[] = [];
  let open: Block | undefined;
  for (const line of text.split("\n").map((one) => one.trim())) {
    if (!line) {
      open = undefined;
    } else if (line.startsWith("## ")) {
      blocks.push({ kind: "heading", lines: [line.slice(3).trim()] });
      open = undefined;
    } else {
      const kind = line.startsWith("- ") ? "list" : "text";
      if (open?.kind !== kind) blocks.push((open = { kind, lines: [] }));
      open.lines.push(kind === "list" ? line.slice(2).trim() : line);
    }
  }
  return blocks;
}

const address = /(https:\/\/[^\s<>"]*[^\s<>".,;:!?)\]])/;

/** Only an https address becomes a link; everything else stays text, whatever it looks like. */
const linked = (line: string): ReactNode[] =>
  line.split(address).map((part, index) =>
    index % 2 === 1 && URL.canParse(part) ? (
      // oxlint-disable-next-line react/no-array-index-key -- a page is written once and never redrawn
      <a key={index} href={part} rel="noopener">
        {part.slice("https://".length)}
      </a>
    ) : (
      part
    ),
  );

export const Words = ({ children }: { children: string }) => (
  <div className="words">
    {blocksOf(children).map(({ kind, lines }, at) => {
      const key = `${kind}-${at}`;
      if (kind === "heading") return <h2 key={key}>{lines[0]}</h2>;
      if (kind === "list")
        return (
          <ul key={key}>
            {lines.map((line, n) => (
              // oxlint-disable-next-line react/no-array-index-key -- see above
              <li key={n}>{linked(line)}</li>
            ))}
          </ul>
        );
      return (
        <p key={key}>
          {lines.flatMap((line, n) =>
            // oxlint-disable-next-line react/no-array-index-key -- see above
            n ? [<br key={`br-${n}`} />, ...linked(line)] : linked(line),
          )}
        </p>
      );
    })}
  </div>
);

/** The start of a text in one line, cut between two words. */
export function start(text: string, length = 140): string {
  const line = blocksOf(text)
    .filter(({ kind }) => kind !== "heading")
    .flatMap(({ lines }) => lines)
    .join(" ");
  if (line.length <= length) return line;
  return `${line.slice(0, line.lastIndexOf(" ", length) || length)}…`;
}
