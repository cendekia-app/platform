// BR-008 prints CDK1: before the code. A reader may already have removed it.
export function scannedCode(raw?: string) {
  return raw?.match(/^(?:CDK1:)?([A-Z2-7]{26})$/)?.[1];
}
