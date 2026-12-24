import { createFileRoute } from "@tanstack/react-router";

import { CatalogPage } from "~/features/library";
import { useScopeUnit } from "~/features/shell";

const CatalogRoute = () => <CatalogPage unit={useScopeUnit()} />;
export const Route = createFileRoute("/library/catalog")({ component: CatalogRoute });
