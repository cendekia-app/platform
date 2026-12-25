import {
  type BiodataAnswer,
  type BiodataPart,
  getSensitiveBiodataPart,
  getStudentBiodata,
  saveSensitiveBiodataPart,
  saveStudentBiodataPart,
} from "@cendekia/api-client/people";

type OpenKey = Parameters<typeof saveStudentBiodataPart>[1];
type SensitiveKey = Parameters<typeof saveSensitiveBiodataPart>[1];

const at = (unit: string, version?: number) => ({
  cache: "no-store" as const,
  headers: { "X-Unit-ID": unit, ...(version && { "If-Match": `"${version}"` }) },
});

export async function biodata(unit: string, student: string) {
  const result = await getStudentBiodata(student, at(unit));
  if (result.status !== 200) throw new Error("getStudentBiodata");
  return result.data.parts;
}

/** Every call is a separate audited read. */
export async function sensitivePart(unit: string, student: string, key: string) {
  const result = await getSensitiveBiodataPart(student, key as SensitiveKey, at(unit));
  if (result.status !== 200) throw new Error("getSensitiveBiodataPart");
  return result.data;
}

/** The key of a part comes from the list the server sent, so it is one the operation knows. */
export async function savePart(
  unit: string,
  student: string,
  { key, sensitive, version }: BiodataPart,
  answers: BiodataAnswer[],
) {
  const options = at(unit, version);
  const result = sensitive
    ? await saveSensitiveBiodataPart(student, key as SensitiveKey, { answers }, options)
    : await saveStudentBiodataPart(student, key as OpenKey, { answers }, options);
  if (result.status !== 200) throw new Error("saveBiodataPart");
  return result.data;
}
