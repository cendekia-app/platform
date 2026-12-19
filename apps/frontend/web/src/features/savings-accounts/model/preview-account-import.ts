/** The preview simulates a dry run from file metadata. No student records are read or uploaded. */
export function previewAccountImport({ name, size }: Pick<File, "name" | "size">) {
  let hash = size;
  for (const char of name) hash = (hash * 31 + char.charCodeAt(0)) >>> 0;
  const rows = 40 + (hash % 160);
  const failed = hash % 5;
  const updated = Math.floor(((rows - failed) * (20 + ((hash >>> 3) % 40))) / 100);
  return { added: rows - failed - updated, updated, failed };
}
