import { cn } from "@cendekia/ui/lib/utils";
import { createElement, Fragment, type ReactNode } from "react";

import type { Formula } from "~/lib/formula";
import { readBlocks, readPieces, type Block, type Piece } from "~/lib/rich-text";

// Pieces come from one text and never move, so their place names them.
/* oxlint-disable react/no-array-index-key */

/** MathML, which the browser draws and a screen reader reads out. */
function drawn(formula: Formula): ReactNode {
  switch (formula.is) {
    case "row":
      return createElement(
        "mrow",
        null,
        ...formula.parts.map((part, i) => <Fragment key={i}>{drawn(part)}</Fragment>),
      );
    case "number":
      return createElement("mn", null, formula.text);
    case "name":
      return createElement("mi", null, formula.text);
    case "sign":
      return createElement("mo", null, formula.text);
    case "words":
      return createElement("mtext", null, formula.text);
    case "fraction":
      return createElement("mfrac", null, drawn(formula.top), drawn(formula.bottom));
    case "root":
      return formula.degree
        ? createElement("mroot", null, drawn(formula.of), drawn(formula.degree))
        : createElement("msqrt", null, drawn(formula.of));
    case "topped":
      return createElement(
        "mover",
        { accent: "true" },
        drawn(formula.base),
        createElement("mo", { stretchy: "true" }, formula.mark),
      );
    default: {
      const { base, up, down } = formula;
      if (up && down) return createElement("msubsup", null, drawn(base), drawn(down), drawn(up));
      return createElement(up ? "msup" : "msub", null, drawn(base), drawn(up ?? down ?? base));
    }
  }
}

const tags = { bold: "strong", italic: "em", underline: "u" } as const;

const drawPiece = (piece: Piece, i: number): ReactNode => {
  if (piece.is === "formula")
    return (
      <Fragment key={i}>
        {createElement(
          "math",
          { displaystyle: "true", className: "text-[1.15em]" },
          drawn(piece.formula),
        )}
      </Fragment>
    );
  if (piece.is !== "words") {
    const Tag = tags[piece.is];
    return <Tag key={i}>{piece.pieces.map(drawPiece)}</Tag>;
  }
  return piece.lang ? (
    <bdi key={i} lang={piece.lang} className="script">
      {piece.text}
    </bdi>
  ) : (
    <Fragment key={i}>{piece.text}</Fragment>
  );
};

/** One line of a question: marks, formulas and words of any script. */
export const Line = ({ text }: { text: string }) => readPieces(text).map(drawPiece);

const plainLine = (text: string) => <Line text={text} />;

/**
 * A text of a question as pupils read it. `line` draws one line another way, for a reading whose sentences can be
 * marked.
 */
export function Words({
  text,
  className,
  line = plainLine,
}: {
  text: string;
  className?: string;
  line?: (text: string, from: number) => ReactNode;
}) {
  const blocks = readBlocks(text);
  /** Where a line starts, which is what a mark in a reading is kept by. */
  const startOf = (index: number) =>
    blocks
      .slice(0, index)
      .reduce((at, block) => at + (block.is === "table" ? 0 : block.text.length + 1), 0);
  return (
    <div className={cn("flex min-w-0 flex-col gap-1.5 wrap-anywhere", className)}>
      {blocks.map((block, i) => (
        <Part key={i} block={block} line={(words) => line(words, startOf(i))} />
      ))}
    </div>
  );
}

function Part({ block, line }: { block: Block; line: (text: string) => ReactNode }) {
  if (block.is === "line") {
    if (!block.text.trim()) return <span className="h-1.5" />;
    return (
      <p dir={block.rtl ? "rtl" : "ltr"} lang={block.lang}>
        {line(block.text)}
      </p>
    );
  }
  const [head = [], ...rows] = block.rows;
  return (
    <div className="max-w-full overflow-x-auto">
      <table className="my-1 border-collapse text-start">
        <thead>
          <tr>
            {head.map((cell, i) => (
              <th key={i} className="border border-current/25 px-3 py-1.5 text-start font-semibold">
                <Line text={cell} />
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row, i) => (
            <tr key={i}>
              {row.map((cell, n) => (
                <td key={n} className="border border-current/25 px-3 py-1.5">
                  <Line text={cell} />
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
