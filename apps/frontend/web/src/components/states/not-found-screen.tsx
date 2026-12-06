import { m } from "@cendekia/i18n/messages";
import { Link } from "@tanstack/react-router";

/** An address that matches no screen, with the way back home. */
export function NotFoundScreen() {
  return (
    <div className="flex flex-col items-start gap-3">
      <p>{m.not_found()}</p>
      <Link to="/" className="text-sm font-medium underline underline-offset-4">
        {m.nav_home()}
      </Link>
    </div>
  );
}
