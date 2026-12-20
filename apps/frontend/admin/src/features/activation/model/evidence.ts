export interface Activation {
  id: string;
  unitId: string;
  activatedOn: string;
  supersedes?: string;
  studentsRecorded: number;
  studentsSubmitted: number;
  classGroupsRecorded: number;
  classGroupsSubmitted: number;
  studentCompleteness: number;
  classGroupCompleteness: number;
}

export interface Draft {
  unitId: string;
  activatedOn: string;
  supersedes?: string;
  supersedeReason?: string;
  overrideReason?: string;
}

export function validPdf(files: File[]) {
  const file = files[0];
  return (
    files.length === 1 &&
    file?.type === "application/pdf" &&
    file.size > 0 &&
    file.size <= 10 * 1024 * 1024
  );
}

export function supersededIds(records: Activation[]) {
  return new Set(records.map((record) => record.supersedes).filter(Boolean));
}
