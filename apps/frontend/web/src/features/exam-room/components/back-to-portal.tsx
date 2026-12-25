import { m } from "@cendekia/i18n/messages";
import { CaretLeftIcon } from "@phosphor-icons/react";
import { Link } from "@tanstack/react-router";

export const BackToPortal = ({ child }: { child: string }) => (
  <Link
    to="/my-children/$childId"
    params={{ childId: child }}
    className="mb-2 flex min-h-11 items-center gap-1 self-start rounded-lg text-sm font-medium text-muted-foreground outline-none hover:text-foreground focus-visible:shadow-focus"
  >
    <CaretLeftIcon aria-hidden />
    {m.exr_back()}
  </Link>
);
