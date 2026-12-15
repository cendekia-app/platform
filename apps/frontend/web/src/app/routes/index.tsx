import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { FoundationHome, SchoolHome } from "~/features/dashboards";
import { useHomeContext } from "~/features/shell";

export const Route = createFileRoute("/")({
  component: Home,
});

function Welcome() {
  return (
    <header>
      <h1 className="text-xl font-semibold">{m.home_title()}</h1>
      <p className="text-sm text-muted-foreground">{m.home_description()}</p>
    </header>
  );
}

/** Ringkasan: the foundation's overview at the foundation tier, the school's for those who lead a unit. */
function Home() {
  const home = useHomeContext();
  if (!home?.leads) return <Welcome />;
  if (home.foundationTier) return <FoundationHome person={home.person} />;
  return <SchoolHome person={home.person} isOn={home.isOn} approvalsRoute={home.approvalsRoute} />;
}
