import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { Segmented } from "@cendekia/ui/components/segmented";
import {
  Sheet,
  SheetTrigger,
  SheetHeader,
  SheetTitle,
  SheetContent,
  SheetBody,
} from "@cendekia/ui/components/sheet";
import { Wizard } from "@cendekia/ui/components/wizard";
import { ArrowUpTrayIcon, DocumentArrowDownIcon } from "@heroicons/react/20/solid";
import { useState } from "react";

import { downloadTable } from "~/lib/spreadsheet";

import { previewAccountImport } from "../model/preview-account-import";

export function AccountImport() {
  return (
    <Sheet>
      <SheetTrigger asChild>
        <Button variant="secondary">
          <ArrowUpTrayIcon />
          {m.savings_import()}
        </Button>
      </SheetTrigger>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{m.savings_import_title()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <ImportSteps />
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}

function ImportSteps() {
  const [step, setStep] = useState(0);
  const [files, setFiles] = useState<File[]>([]);
  const [mode, setMode] = useState<"add" | "upsert">("upsert");
  const file = files[0];
  const valid =
    file && /\.(xlsx|csv)$/i.test(file.name) && file.size > 0 && file.size <= 10 * 1024 * 1024;
  const preview = file && previewAccountImport(file);
  const count = preview ? preview.added + (mode === "upsert" ? preview.updated : 0) : 0;
  if (step === 3) return <output>{m.savings_import_done({ count })}</output>;
  return (
    <Wizard
      steps={[
        { key: "file", label: m.savings_import_file() },
        { key: "review", label: m.savings_import_review() },
        { key: "confirm", label: m.savings_import_confirm() },
      ]}
      current={step}
      onStep={setStep}
      canNext={!!valid}
      finishLabel={m.savings_import()}
      onFinish={() => setStep(3)}
    >
      {step === 0 && (
        <div className="space-y-3">
          <Button variant="secondary" onClick={() => void template()}>
            <DocumentArrowDownIcon />
            {m.savings_import_template()}
          </Button>
          <FileDrop
            files={files}
            onFiles={setFiles}
            multiple={false}
            maxBytes={10 * 1024 * 1024}
            accept=".csv,.xlsx"
            hint={m.savings_import_hint()}
          />
          {file && !valid && <p role="alert">{m.savings_import_invalid()}</p>}
        </div>
      )}
      {step === 1 && preview && (
        <div className="space-y-3">
          <p>{m.savings_import_counts(preview)}</p>
          <Segmented
            value={mode}
            onChange={setMode}
            label={m.savings_import_title()}
            options={[
              { value: "add", label: m.savings_import_add() },
              { value: "upsert", label: m.savings_import_update() },
            ]}
          />
        </div>
      )}
      {step === 2 && <p>{m.savings_import_summary({ count })}</p>}
    </Wizard>
  );
}
const template = () =>
  downloadTable(
    {
      header: [
        "NIS",
        m.savings_accounts_col_student(),
        m.savings_accounts_col_class(),
        m.savings_import_opening(),
        m.savings_import_guardian(),
      ],
      rows: [],
    },
    "rekening",
    "xlsx",
  );
