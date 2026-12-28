import { m } from "@cendekia/i18n/messages";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Tag } from "@cendekia/ui/components/tag";
import type { ReactNode } from "react";

import { env } from "~/lib/env";

import { dataKinds, openPaths } from "../model/standing";
import { CopyLine } from "./copy-line";

const base = new URL("/api/v1/integration/open", env.VITE_API_URL).href;
const example = `curl -H "X-API-Key: cdk_test_…" ${base}/class-groups`;
const message = JSON.stringify(
  {
    id: "msg_…",
    type: "student.class_changed",
    createdAt: "2027-01-11T01:30:00Z",
    data: { studentId: "…", classGroupId: "…" },
  },
  null,
  2,
);

/** What the developer of the other system needs to start, for the operator to pass on. */
export function GuideSheet({ onClose }: { onClose: () => void }) {
  return (
    <Sheet open onOpenChange={(visible) => !visible && onClose()}>
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.api_guide()}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-6 text-sm">
          <Part title={m.api_guide_request()}>
            <CopyLine text={example} label={m.api_guide_example()} />
            <p>{m.api_guide_key()}</p>
            <p>{m.api_guide_limit()}</p>
          </Part>
          <Part title={m.api_guide_paths()}>
            <CopyLine text={base} label={m.api_guide_base()} />
            <ul className="divide-y">
              {openPaths.map(({ path, about, data }) => (
                <li key={path} className="flex items-start justify-between gap-4 py-2.5">
                  <span className="min-w-0">
                    <span className="block font-medium">{about()}</span>
                    <span className="block font-mono wrap-anywhere text-muted-foreground">
                      {path}
                    </span>
                  </span>
                  <Tag>{dataKinds[data].name()}</Tag>
                </li>
              ))}
            </ul>
          </Part>
          <Part title={m.api_hooks()}>
            <pre className="overflow-x-auto rounded-lg bg-subtle p-3 font-mono">{message}</pre>
            <p>{m.api_guide_ids()}</p>
            <p>{m.api_guide_answer()}</p>
            <p>
              {m.api_guide_sign()}{" "}
              <a
                className="text-primary underline underline-offset-4"
                href="https://github.com/standard-webhooks/standard-webhooks"
                target="_blank"
                rel="noreferrer"
              >
                Standard Webhooks
              </a>
            </p>
          </Part>
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}

function Part({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-3">
      <h3 className="font-semibold">{title}</h3>
      {children}
    </section>
  );
}
