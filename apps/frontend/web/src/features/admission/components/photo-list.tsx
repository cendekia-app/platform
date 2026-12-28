import type { IntakeDocumentsItem, OwnApplication } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { CameraIcon, CheckCircleIcon } from "@phosphor-icons/react";
import { useRef } from "react";

import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { missingPhotos } from "~/lib/admission-standing";

import { ownApplicationApi } from "../hooks/own-application-api";
import { paperName } from "../model/intake";

type Props = {
  code: string;
  own: OwnApplication;
  /** The papers asked now: those of the registration, or those that follow once the child has the seat. */
  documents: readonly IntakeDocumentsItem[];
  onChanged: (next: OwnApplication) => void;
};

/** One photo per document the school asks for. The family sees that a photo arrived, not the photo itself. */
export function PhotoList({ code, own, documents, onChanged }: Props) {
  const missing = missingPhotos(documents, own.photos);
  return (
    <section className="flex min-w-0 flex-col gap-2">
      <h2 className="text-md font-semibold">{m.apply_photos()}</h2>
      <p className="text-sm text-muted-foreground">
        {missing ? m.apply_photos_missing({ count: missing }) : m.apply_photos_complete()}
      </p>
      <ul className="divide-y">
        {documents.map((document) => (
          <PhotoRow
            key={document}
            code={code}
            document={document}
            name={paperName(document, own.wave.ownPapers)}
            there={own.photos.includes(document)}
            onChanged={onChanged}
          />
        ))}
      </ul>
    </section>
  );
}

function PhotoRow({
  code,
  document,
  name,
  there,
  onChanged,
}: {
  code: string;
  document: IntakeDocumentsItem;
  name: string;
  there: boolean;
  onChanged: (next: OwnApplication) => void;
}) {
  const input = useRef<HTMLInputElement>(null);
  const put = useCommand<File, OwnApplication>({
    send: (_, file) => ownApplicationApi.putPhoto(code, document, file),
    done: onChanged,
  });
  const remove = useCommand<void, OwnApplication>({
    send: () => ownApplicationApi.removePhoto(code, document),
    done: onChanged,
  });
  return (
    <li className="py-3 text-sm">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="flex min-w-0 flex-col">
          <span className="font-medium">{name}</span>
          <span className="flex items-center gap-1 text-muted-foreground">
            {there && <CheckCircleIcon weight="fill" aria-hidden className="text-success" />}
            {there ? m.apply_photo_there() : m.apply_photo_none()}
          </span>
        </span>
        <span className="flex gap-2">
          {there && (
            <Button
              variant="ghost"
              loading={remove.busy}
              disabled={put.busy}
              aria-label={m.apply_photo_remove({ document: name })}
              onClick={() => remove.run()}
            >
              {m.account_remove()}
            </Button>
          )}
          <Button
            loading={put.busy}
            disabled={remove.busy}
            aria-label={
              there
                ? m.apply_photo_replace({ document: name })
                : m.apply_photo_add({ document: name })
            }
            onClick={() => input.current?.click()}
          >
            <CameraIcon aria-hidden />
            {there ? m.apply_replace() : m.apply_add()}
          </Button>
        </span>
      </div>
      <input
        ref={input}
        type="file"
        hidden
        accept="image/png,image/jpeg"
        aria-label={name}
        onChange={(event) => {
          const file = event.target.files?.[0];
          if (file) put.run(file);
          // The same file can be chosen again after a failed try.
          event.target.value = "";
        }}
      />
      <Failure text={put.failure ?? remove.failure} />
    </li>
  );
}
