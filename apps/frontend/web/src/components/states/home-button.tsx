import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { HouseIcon } from "@phosphor-icons/react";
import { Link } from "@tanstack/react-router";

/**
 * The way out of every status screen: back to Beranda in the same workspace, the primary action unless the screen
 * offers a retry.
 */
export function HomeButton({ variant = "primary" }: { variant?: "primary" | "secondary" }) {
  return (
    <Button asChild variant={variant}>
      <Link to="/" search>
        <HouseIcon aria-hidden />
        {m.status_home()}
      </Link>
    </Button>
  );
}
