import type { Intake } from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { admissionApi } from "../hooks/admission-api";
import { day, waveName } from "../model/intake";
import { AskDialog } from "./ask-dialog";

/** The principal opens a wave, or ends its registration early. */
export function WaveDialog({
  unit,
  wave,
  kind,
  onSaved,
  onClose,
}: {
  unit: string;
  wave: Intake;
  kind: "open" | "close";
  onSaved: (wave: Intake) => void;
  onClose: () => void;
}) {
  const name = waveName(wave);
  if (kind === "close")
    return (
      <AskDialog
        title={m.adm_close_ask({ name })}
        about={m.adm_close_about()}
        submit={m.adm_close()}
        send={() => admissionApi.close(unit, wave)}
        {...{ onSaved, onClose }}
      />
    );
  return (
    <AskDialog
      title={m.adm_open_ask({ name })}
      about={m.adm_open_about({
        seats: formatNumber(wave.seats),
        from: day(wave.opensOn),
        to: day(wave.endsOn),
      })}
      submit={m.adm_open()}
      send={() => admissionApi.open(unit, wave)}
      {...{ onSaved, onClose }}
    />
  );
}
