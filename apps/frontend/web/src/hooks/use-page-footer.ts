import { useId, useLayoutEffect } from "react";

/** A CSS string that holds any name safely: every sign but letters, digits and spaces is written as its code. */
export const cssText = (text: string) =>
  `"${text.replace(/[^\p{L}\p{N} ]/gu, (sign) => `\\${sign.codePointAt(0)!.toString(16)} `)}"`;

/**
 * Prints a line at the foot of every page of one document, with page numbers that start at 1. It returns the page name
 * for the document's `page` style. The browser needs a stylesheet for this; an adopted one works under the strictest policy.
 */
export function usePageFooter(text: string, pageLabel: string): string {
  const page = `doc-${useId().replaceAll(/[^a-zA-Z0-9]/g, "")}`;
  useLayoutEffect(() => {
    if (!("adoptedStyleSheets" in document) || !("replaceSync" in CSSStyleSheet.prototype))
      return undefined;
    const line = "border-top: 0.75pt solid #111111; padding-top: 1.5mm; vertical-align: top;";
    const type = "font: italic bold 7pt 'Courier New', monospace; color: #111111;";
    const sheet = new CSSStyleSheet();
    sheet.replaceSync(`@page ${page} {
      size: A4;
      margin: 14mm 19mm 20mm 20mm;
      counter-increment: ${page};
      @bottom-left { ${line} ${type} width: 80%; text-align: left; content: ${cssText(text)}; }
      @bottom-right { ${line} ${type} width: 20%; text-align: right; content: ${cssText(pageLabel)} " : " counter(${page}); }
    }`);
    document.adoptedStyleSheets = [...document.adoptedStyleSheets, sheet];
    return () => {
      document.adoptedStyleSheets = document.adoptedStyleSheets.filter((one) => one !== sheet);
    };
  }, [page, text, pageLabel]);
  return page;
}
