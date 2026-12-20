import { createFileRoute } from "@tanstack/react-router";

import { DeliveryPage } from "~/features/shell";

export const Route = createFileRoute("/deliveries")({ component: DeliveryPage });
