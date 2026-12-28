import { createFileRoute } from "@tanstack/react-router";

import { CustomFieldsPage } from "~/features/settings";
import { useCanAct } from "~/features/shell";

const CustomFieldsRoute = () => (
  <CustomFieldsPage
    canEdit={useCanAct("/configuration/custom-fields", "setting.custom_field.update")}
  />
);

export const Route = createFileRoute("/configuration/custom-fields")({
  component: CustomFieldsRoute,
});
