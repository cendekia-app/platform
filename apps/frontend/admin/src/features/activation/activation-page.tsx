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
    <main className="mx-auto grid max-w-6xl gap-5 p-4 sm:p-6 lg:p-8">
      <header className="grid gap-1">
        <p className="text-sm text-muted-foreground">{m.console_title()}</p>
        <a href="/credits" className="text-sm underline">
          {m.prepaid_credits()}
        </a>
        <a href="/plans" className="text-sm underline">
          {m.prepaid_plans()}
        </a>
        <a href="/reconciliation-runs" className="text-sm underline">
          {m.runs_title()}
        </a>
        <h1 ref={title} tabIndex={-1} className="text-2xl font-semibold">
          {m.activation_title()}
        </h1>
        <a className="w-fit text-sm text-primary underline" href="/regional-checks">
          {m.regional_title()}
        </a>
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
    </main>
  );
}
