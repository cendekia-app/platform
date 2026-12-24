import { m } from "@cendekia/i18n/messages";
import { Notice } from "@cendekia/ui/components/notice";

/** What a keeper must know before giving anything to the pupil. */
export function AllergyNotice({ note }: { note: string }) {
  if (!note) return <p className="text-sm text-muted-foreground">{m.hps_note_none()}</p>;
  return (
    <Notice tone="warning" title={m.hps_note()}>
      <span className="block whitespace-pre-line">{note}</span>
    </Notice>
  );
}
