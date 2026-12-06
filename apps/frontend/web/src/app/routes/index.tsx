import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/")({
  component: Home,
});

function Home() {
  return (
    <header>
      <h1 className="text-xl font-semibold">{m.home_title()}</h1>
      <p className="text-sm text-muted-foreground">{m.home_description()}</p>
    </header>
  );
}
