import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { useState } from "react";

import { ObservationList } from "./observation-list";

/** The observations of a child beside the narrative of their report card (0060 FR-015). */
export function ObservationsBeside(props: { unit: string; child: string; semester: string }) {
  const [shown, show] = useState(false);
  return (
    <div className="flex flex-col gap-3">
      <Button
        className="self-start pointer-coarse:min-h-11"
        aria-expanded={shown}
        onClick={() => show(!shown)}
      >
        {shown ? m.obs_hide() : m.obs_show()}
      </Button>
      {shown && (
        <div className="rounded-lg bg-subtle p-4">
          <ObservationList {...props} />
        </div>
      )}
    </div>
  );
}
