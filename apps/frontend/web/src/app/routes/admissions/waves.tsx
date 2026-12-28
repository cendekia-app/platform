import { createFileRoute } from "@tanstack/react-router";

import { IntakesPage } from "~/features/admission";
import { useCanDecide, useIsReleased, useReadPermission, useScopeUnit } from "~/features/shell";

const path = "/admissions/waves";
function WavesRoute() {
  const unit = useScopeUnit();
  const can = {
    prepare: useCanDecide(path, "admission.intake.create"),
    publish: useCanDecide(path, "admission.intake.publish"),
    register: useCanDecide(path, "admission.application.review"),
    propose: useCanDecide(path, "admission.ranking.preview"),
    decide: useCanDecide(path, "admission.ranking.publish"),
    enrol: useCanDecide(path, "admission.application.convert"),
    record: useCanDecide(path, "admission.step_result.update"),
    online: useIsReleased("admission.online"),
    page: useCanDecide(path, "admission.portal.update"),
    sensitive: {
      read: useReadPermission("people.sensitive_biodata.read"),
      write: useCanDecide(path, "people.sensitive_biodata.update"),
    },
    central: useIsReleased("admission.central"),
  };
  return <IntakesPage key={unit} unit={unit} can={can} />;
}
export const Route = createFileRoute("/admissions/waves")({ component: WavesRoute });
