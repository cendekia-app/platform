import type {
  AffairsPupils,
  AidList,
  AidProgress,
  AidProposal,
  AidRecord,
} from "@cendekia/api-client/affairs";
import type { Student } from "@cendekia/api-client/people";

export type AffairsRepository = {
  pupils(unit: string, classId?: string): Promise<AffairsPupils>;
  aid(unit: string, cursor?: string): Promise<AidList>;
  addAid(unit: string, key: string, body: AidProposal): Promise<AidRecord>;
  saveAid(
    unit: string,
    record: Pick<AidRecord, "id" | "version">,
    body: AidProgress,
  ): Promise<AidRecord>;
  biodata(unit: string, student: string): Promise<Student>;
};
