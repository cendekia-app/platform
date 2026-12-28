import { m } from "@cendekia/i18n/messages";
import { createFileRoute, useNavigate } from "@tanstack/react-router";

import { PickUnit } from "~/components/states/pick-unit";
import { guideFor, HelpPage } from "~/features/help";
import { useIsReleased } from "~/features/shell";

import { useHelpAccess } from "./-help-access";

function HelpRoute() {
  const { unit, roles, ...access } = useHelpAccess();
  const guides = useIsReleased("billing.help_guides");
  const navigate = useNavigate();
  if (!unit) return <PickUnit title={m.help_title()} />;
  const page = access.origin?.page;
  const guide = guideFor(
    page?.route,
    roles.map(({ key }) => key),
  );
  const title = {
    page: () => m.help_guide_page({ page: page?.name ?? "" }),
    role: () =>
      m.help_guide_role({
        role: roles.find(({ key }) => guide.about === "role" && key === guide.role)?.label ?? "",
      }),
    all: m.help_guide_home,
  }[guide.about]();
  return (
    <HelpPage
      key={unit}
      unit={unit}
      {...access}
      guide={guides ? { url: guide.url, title } : undefined}
      onOpen={(questionId) =>
        void navigate({ to: "/help/questions/$questionId", params: { questionId }, search: true })
      }
    />
  );
}
export const Route = createFileRoute("/help")({ component: HelpRoute });
