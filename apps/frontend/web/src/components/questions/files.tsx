import type { ExamMedia } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { FileImage } from "@cendekia/ui/components/file-image";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { cn } from "@cendekia/ui/lib/utils";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createContext,
  type ReactNode,
  use,
  useEffect,
  useEffectEvent,
  useRef,
  useState,
} from "react";

type Source = {
  /** Keeps the files of two places apart: a school, or one exam of a student. */
  scope: string;
  load: (file: string) => Promise<Blob>;
};

const Files = createContext<Source>({
  scope: "",
  load: () => Promise.reject(new Error("no files")),
});

const queryOf = ({ scope, load }: Source, file: string) => ({
  queryKey: ["question-file", scope, file],
  queryFn: () => load(file),
  // A file never changes; another picture is another file.
  staleTime: Infinity,
  gcTime: Infinity,
});

/**
 * Says where the pictures and sounds inside come from. `ahead` are read at once, so that a weak connection later does
 * not matter. Nothing of them stays after leaving.
 */
export function QuestionFiles({
  scope,
  load,
  ahead,
  children,
}: Source & { ahead?: readonly string[]; children: ReactNode }) {
  const client = useQueryClient();
  const source = { scope, load };
  const fetchAhead = useEffectEvent(() => {
    for (const file of ahead ?? []) void client.prefetchQuery(queryOf(source, file));
  });
  useEffect(() => {
    fetchAhead();
    return () => client.removeQueries({ queryKey: ["question-file", scope] });
  }, [client, scope]);
  return <Files value={source}>{children}</Files>;
}

const useFile = ({ fileId }: ExamMedia) => useQuery(queryOf(use(Files), fileId));

/** Every file a list of questions shows or plays. */
export const filesOf = (
  questions: readonly {
    passagePicture?: ExamMedia;
    picture?: ExamMedia;
    audio?: ExamMedia;
    options: readonly { picture?: ExamMedia }[];
  }[],
) => [
  ...new Set(
    questions
      .flatMap(({ passagePicture, picture, audio, options }) => [
        passagePicture,
        picture,
        audio,
        ...options.map((option) => option.picture),
      ])
      .flatMap((media) => (media ? [media.fileId] : [])),
  ),
];

/** Without its picture a question may make no sense, so a failure says so and tries again on a press. */
const Missing = ({ media, onRetry }: { media: ExamMedia; onRetry: () => void }) => (
  <span className="flex flex-wrap items-center gap-3 rounded-md bg-subtle px-3 py-2 text-sm">
    <span className="min-w-0 flex-1">{m.exm_file_missing({ alt: media.alt })}</span>
    <Button type="button" className="min-h-11" onClick={onRetry}>
      {m.exm_file_retry()}
    </Button>
  </span>
);

/**
 * A picture of a question, on white because a diagram is drawn for paper. With `zoom` a press shows it as large as the
 * screen; inside an option the press belongs to the option.
 */
export function Picture({
  media,
  zoom,
  className,
}: {
  media: ExamMedia;
  zoom?: boolean;
  className?: string;
}) {
  const { data, isError, refetch } = useFile(media);
  const [large, enlarge] = useState(false);
  if (isError) return <Missing media={media} onRetry={() => void refetch()} />;
  if (!data) return <Skeleton className={cn("h-40 w-full max-w-sm", className)} />;
  const image = (
    <FileImage
      file={data}
      alt={media.alt}
      className={cn("max-h-80 max-w-full rounded-md bg-white object-contain", className)}
    />
  );
  if (!zoom) return image;
  return (
    <>
      <button
        type="button"
        aria-label={m.exm_picture_zoom({ alt: media.alt })}
        className="max-w-full cursor-zoom-in self-start rounded-md outline-none focus-visible:shadow-focus"
        onClick={() => enlarge(true)}
      >
        {image}
      </button>
      {large && (
        <Dialog open onOpenChange={enlarge}>
          <DialogContent className="sm:max-w-5xl" aria-describedby={undefined}>
            <DialogHeader>
              <DialogTitle>{m.exm_picture()}</DialogTitle>
            </DialogHeader>
            <DialogBody>
              <FileImage
                file={data}
                alt={media.alt}
                className="max-h-[75dvh] w-full rounded-md bg-white object-contain"
              />
            </DialogBody>
          </DialogContent>
        </Dialog>
      )}
    </>
  );
}

/** A sound to listen to, as often as needed. */
export function Sound({ media }: { media: ExamMedia }) {
  const { data, isError, refetch } = useFile(media);
  const player = useRef<HTMLAudioElement>(null);
  useEffect(() => {
    const node = player.current;
    if (!node || !data) return undefined;
    const url = URL.createObjectURL(data);
    node.src = url;
    return () => URL.revokeObjectURL(url);
  }, [data]);
  if (isError) return <Missing media={media} onRetry={() => void refetch()} />;
  if (!data) return <Skeleton className="h-12 w-full max-w-md" />;
  return (
    <figure className="flex max-w-md flex-col gap-1.5">
      {/* The words beside it say what is heard; a transcript would give a listening question away. */}
      {/* oxlint-disable-next-line jsx-a11y/media-has-caption */}
      <audio
        ref={player}
        controls
        controlsList="nodownload noplaybackrate"
        className="w-full"
        aria-label={media.alt}
      />
      <figcaption className="text-sm text-muted-foreground">{media.alt}</figcaption>
    </figure>
  );
}
