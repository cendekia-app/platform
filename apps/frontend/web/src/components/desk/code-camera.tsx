import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { XIcon } from "@phosphor-icons/react";
import { useEffect, useEffectEvent, useRef } from "react";

type Detector = { detect: (video: HTMLVideoElement) => Promise<{ rawValue: string }[]> };
type NativeDetector = (new (options: { formats: string[] }) => Detector) & {
  getSupportedFormats?: () => Promise<string[]>;
};

const cardFormats: readonly string[] = ["qr_code"];

/** The browser's own reader where it has one; Safari and Firefox do not, so they load a small one that knows only QR. */
async function codeDetector(wanted: readonly string[]): Promise<Detector> {
  const Native = (window as Window & { BarcodeDetector?: NativeDetector }).BarcodeDetector;
  const known = (await Native?.getSupportedFormats?.()) ?? cardFormats;
  if (Native && known.includes("qr_code"))
    return new Native({ formats: wanted.filter((format) => known.includes(format)) });
  const { BarcodeDetector } = await import("qr/decode.js");
  return new BarcodeDetector({ formats: ["qr_code"] });
}

/** Reads one code with the camera. Frames stay on the device; only an accepted code leaves this component. */
export function CodeCamera({
  label,
  accept,
  formats = cardFormats,
  onRead,
  onDenied,
  onClose,
}: {
  label: string;
  /** The code in what was read; undefined for anything else in view. */
  accept: (raw: string) => string | undefined;
  /** Kinds of code to look for, QR among them. */
  formats?: readonly string[];
  onRead: (code: string) => void;
  onDenied: () => void;
  onClose: () => void;
}) {
  const video = useRef<HTMLVideoElement>(null);
  const read = useEffectEvent(onRead);
  const denied = useEffectEvent(onDenied);
  const accepted = useEffectEvent(accept);
  const detector = useEffectEvent(() => codeDetector(formats));
  useEffect(() => {
    let stopped = false;
    let stream: MediaStream | undefined;
    let timer: number | undefined;
    const release = () => stream?.getTracks().forEach((track) => track.stop());
    async function scan(reader: Detector, frame: HTMLVideoElement): Promise<void> {
      if (stopped) return;
      const found = await reader.detect(frame);
      if (stopped) return;
      // Two cards or books in view could be either one, so only a single one counts.
      const codes = found.flatMap(({ rawValue }) => accepted(rawValue) ?? []);
      if (codes.length === 1 && codes[0]) read(codes[0]);
      else timer = window.setTimeout(() => void scan(reader, frame).catch(fail), 200);
    }
    function fail() {
      if (!stopped) denied();
    }
    async function start() {
      const [camera, reader] = await Promise.all([
        navigator.mediaDevices.getUserMedia({
          video: { facingMode: { ideal: "environment" } },
          audio: false,
        }),
        detector(),
      ]);
      stream = camera;
      const preview = video.current;
      if (stopped || !preview) {
        release();
        return;
      }
      preview.srcObject = camera;
      await preview.play();
      await scan(reader, preview);
    }
    start().catch(fail);
    return () => {
      stopped = true;
      window.clearTimeout(timer);
      release();
    };
  }, []);
  return (
    <div className="flex flex-col gap-2">
      <video
        ref={video}
        muted
        playsInline
        aria-label={label}
        className="aspect-4/3 max-h-80 w-full rounded-lg bg-subtle object-cover"
      />
      <Button type="button" onClick={onClose}>
        <XIcon />
        {m.teller_camera_close()}
      </Button>
    </div>
  );
}
