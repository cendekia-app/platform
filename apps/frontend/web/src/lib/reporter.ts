import { createReporter } from "@cendekia/observability";

import { env } from "~/lib/env";

/**
 * The web app's error reporter. Reports go to the console until the Grafana Faro
 * transport is added; personal data is redacted either way.
 */
export const reporter = createReporter({ release: env.VITE_APP_VERSION, env: env.VITE_APP_ENV });
