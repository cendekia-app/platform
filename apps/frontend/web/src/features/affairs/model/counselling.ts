import type { CounsellingNote } from "@cendekia/api-client/affairs";
import { m } from "@cendekia/i18n/messages";

export const guidanceFields: Record<CounsellingNote["field"], () => string> = {
  personal: m.aff_bk_personal,
  social: m.aff_bk_social,
  learning: m.aff_bk_learning,
  career: m.aff_bk_career,
};
