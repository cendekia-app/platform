import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DeviceMobileIcon, XIcon } from "@phosphor-icons/react";

import { usePortalApp } from "../hooks/use-portal-app";

/** A quiet offer to put the portal on the home screen. `show` waits until there is something to come back for. */
export function InstallOffer({ show }: { show: boolean }) {
  const { offer, install, close } = usePortalApp();
  if (!show || !offer) return null;
  return (
    <aside
      aria-label={m.install_title()}
      className="mt-6 flex items-start gap-3 rounded-xl bg-card p-4 text-sm shadow-card"
    >
      <DeviceMobileIcon aria-hidden className="mt-0.5 size-5 shrink-0 text-primary" />
      <div className="flex min-w-0 flex-1 flex-col items-start gap-3">
        <div>
          <p className="font-medium">{m.install_title()}</p>
          <p className="text-muted-foreground">
            {offer === "iphone" ? m.install_iphone() : m.install_about()}
          </p>
        </div>
        {offer === "button" && <Button onClick={() => void install()}>{m.install_do()}</Button>}
      </div>
      <Button variant="ghost" size="icon" aria-label={m.install_close()} onClick={close}>
        <XIcon aria-hidden />
      </Button>
    </aside>
  );
}
