import { createFileRoute } from "@tanstack/react-router";

import { SitePage } from "~/features/school-site";
import { useCanDecide, useScopeUnit } from "~/features/shell";

const path = "/publishing/website";
const WebsiteRoute = () => (
  <SitePage
    unit={useScopeUnit()}
    can={{
      write: useCanDecide(path, "communication.site.update"),
      publish: useCanDecide(path, "communication.site.publish"),
    }}
  />
);
export const Route = createFileRoute("/publishing/website")({ component: WebsiteRoute });
