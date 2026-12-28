import type { VocationalPartner } from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";

export const partnerKinds: Record<VocationalPartner["kind"], () => string> = {
  business: m.voc_kind_business,
  industry: m.voc_kind_industry,
  state_company: m.voc_kind_state_company,
  government: m.voc_kind_government,
  school: m.voc_kind_school,
  other: m.voc_kind_other,
};
