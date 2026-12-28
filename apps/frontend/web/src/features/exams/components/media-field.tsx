import type { ExamMedia } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { ImageIcon, SpeakerHighIcon, TrashIcon } from "@phosphor-icons/react";
import { useMutation } from "@tanstack/react-query";
import { createContext, use, useRef } from "react";
import { toast } from "sonner";

import { errorMessage, FormError } from "~/api/errors";
import { Picture, Sound } from "~/components/questions/files";
import { formPhoto } from "~/lib/form-photo";

import { examApi } from "../hooks/exam-api";

/** The school the files belong to. */
export const FileUnit = createContext("");

const mostPicture = 1024 * 1024;
const mostSound = 4 * 1024 * 1024;

/** A small PNG or WebP stays as sharp as it was drawn; a photo becomes small enough to load on a weak connection. */
const small = (file: File) =>
  file.size <= mostPicture && (file.type === "image/png" || file.type === "image/webp")
    ? Promise.resolve<Blob>(file)
    : formPhoto(file);

/** Picks a picture or a sound for one place of a question. */
export function MediaButton({
  sound,
  label,
  onAdd,
}: {
  sound?: boolean;
  label: string;
  onAdd: (media: ExamMedia) => void;
}) {
  const unit = use(FileUnit);
  const input = useRef<HTMLInputElement>(null);
  const sending = useMutation({
    meta: { toldInPlace: true },
    mutationFn: async (file: File) => {
      if (sound && file.size > mostSound) throw new FormError(m.exm_sound_large());
      return examApi.addFile(unit, sound ? file : await small(file));
    },
    onSuccess: ({ id }) => onAdd({ fileId: id, alt: "" }),
    onError: (error) =>
      toast.error(error instanceof FormError ? error.message : errorMessage(error)),
  });
  const Icon = sound ? SpeakerHighIcon : ImageIcon;
  return (
    <>
      <Button
        type="button"
        variant="ghost"
        size="icon"
        aria-label={label}
        title={label}
        loading={sending.isPending}
        onClick={() => input.current?.click()}
      >
        <Icon aria-hidden />
      </Button>
      <input
        ref={input}
        type="file"
        hidden
        aria-label={label}
        accept={sound ? "audio/mpeg,audio/mp4,audio/x-m4a,audio/ogg,audio/wav" : "image/*"}
        onChange={(event) => {
          const [file] = event.target.files ?? [];
          event.target.value = "";
          if (file) sending.mutate(file);
        }}
      />
    </>
  );
}

/** What was picked, with the words for who cannot see or hear it. */
export function MediaField({
  media,
  sound,
  onChange,
}: {
  media?: ExamMedia;
  sound?: boolean;
  onChange: (media: ExamMedia | undefined) => void;
}) {
  if (!media) return null;
  return (
    <div className="flex flex-col gap-3 rounded-md bg-subtle p-3">
      {sound ? <Sound media={media} /> : <Picture media={media} className="max-h-48 self-start" />}
      <div className="flex items-end gap-2">
        <Field
          className="min-w-0 flex-1"
          label={sound ? m.exm_sound_alt() : m.exm_picture_alt()}
          hint={sound ? m.exm_sound_alt_hint() : m.exm_picture_alt_hint()}
        >
          <Input
            required
            maxLength={300}
            pattern=".*\S.*"
            value={media.alt}
            onChange={(event) => onChange({ ...media, alt: event.target.value })}
          />
        </Field>
        <Button
          type="button"
          variant="ghost"
          size="icon"
          aria-label={sound ? m.exm_sound_remove() : m.exm_picture_remove()}
          onClick={() => onChange(undefined)}
        >
          <TrashIcon aria-hidden />
        </Button>
      </div>
    </div>
  );
}
