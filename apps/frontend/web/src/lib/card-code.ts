const mark = "CDK1:";
/** What the QR on a card says (spec 0026, BR-008). It carries no personal data. */
export const printedCode = (code: string) => mark + code;

/** The code in what a reader saw. A reader may already have removed the mark in front. */
export function scannedCode(raw?: string) {
  return raw?.match(/^(?:CDK1:)?([A-Z2-7]{26})$/)?.[1];
}
