import { m } from "@cendekia/i18n/messages";
import { useRef, useState } from "react";

import { ActivationForm } from "./components/activation-form";
import { ActivationHistory } from "./components/activation-history";
import { useActivationHistory } from "./hooks/use-activations";
import type { Activation } from "./model/evidence";

export function ActivationPage() {
  const history = useActivationHistory();
  const [correction, setCorrection] = useState<Activation>();
  const [revision, setRevision] = useState(0);
  const [saving, setSaving] = useState(false);
  const [confirmed, setConfirmed] = useState(false);
  const title = useRef<HTMLHeadingElement>(null);
  function edit(record?: Activation) {
    setConfirmed(false);
    setCorrection(record);
    title.current?.focus();
  }
  function saved() {
    edit();
    setConfirmed(true);
    setRevision((value) => value + 1);
    history.load();
  }
  return (
    <>
      <header className="grid gap-1">
        <h1 ref={title} tabIndex={-1} className="text-2xl font-semibold">
          {m.activation_title()}
        </h1>
        {confirmed && <output className="text-sm font-medium">{m.activation_saved()}</output>}
      </header>
      <div className="grid items-start gap-5 lg:grid-cols-2">
        <div className="grid min-w-0 gap-3">
          {!history.denied && (!history.busy || history.page.items.length > 0) && (
            <ActivationForm
              key={correction?.id ?? revision}
              correction={correction}
              onBusy={setSaving}
              onEdit={() => setConfirmed(false)}
              disabled={!!history.failure || history.busy}
              onCancel={() => edit()}
              onSaved={saved}
            />
          )}
        </div>
        <ActivationHistory history={history} onCorrect={edit} saving={saving} />
      </div>
    </>
  );
}
