import { createFileRoute } from "@tanstack/react-router";

import { RegisterPage } from "~/features/administration";
import { useScopeUnit } from "~/features/shell";

const BooksRoute = () => <RegisterPage unit={useScopeUnit()} />;
export const Route = createFileRoute("/administration/books")({ component: BooksRoute });
