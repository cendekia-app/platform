/** One `accept` token (".xlsx", "image/*", "application/pdf") against a file. */
function matches(file: File, token: string): boolean {
  if (token.startsWith(".")) return file.name.toLowerCase().endsWith(token);
  if (token.endsWith("/*")) return file.type.startsWith(token.slice(0, -1));
  return file.type === token;
}

/** The browser applies `accept` to its file dialog only, so a dropped file is checked here. */
export function accepts(file: File, accept?: string): boolean {
  const tokens = accept
    ?.toLowerCase()
    .split(",")
    .map((token) => token.trim())
    .filter(Boolean);
  return !tokens?.length || tokens.some((token) => matches(file, token));
}

/** "340 KB" or "1,4 MB". */
export function fileSize(bytes: number): string {
  if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} KB`;
  return `${(bytes / 1024 / 1024).toLocaleString("id-ID", { maximumFractionDigits: 1 })} MB`;
}

/** The short kind shown on a file without a picture: "PDF", "XLSX". */
export function fileKind(name: string): string {
  const end = name.lastIndexOf(".");
  return end > 0 ? name.slice(end + 1, end + 5).toUpperCase() : "";
}
