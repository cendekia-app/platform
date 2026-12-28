import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { XIcon } from "@phosphor-icons/react";
import { useEffect, useEffectEvent, useRef } from "react";

import { scannedCode } from "../model/card-code";

type Detector = { detect: (video: HTMLVideoElement) => Promise<{ rawValue: string }[]> };
type NativeDetector = (new (options: { formats: string[] }) => Detector) & {
  getSupportedFormats?: () => Promise<string[]>;
};

/** The browser's own reader where it has one; Safari and Firefox do not, so they load a small one. */
async function qrDetector(): Promise<Detector> {
  const Native = (window as Window & { BarcodeDetector?: NativeDetector }).BarcodeDetector;
  const formats = (await Native?.getSupportedFormats?.()) ?? ["qr_code"];
  if (Native && formats.includes("qr_code")) return new Native({ formats: ["qr_code"] });
  const { BarcodeDetector } = await import("qr/decode.js");
  return new BarcodeDetector({ formats: ["qr_code"] });
}

/** Reads a savings card with the camera. Frames stay on the device; only a decoded card code leaves this component. */
export function CardCamera({
  onRead,
  onDenied,
  onClose,
}: {
  onRead: (code: string) => void;
  onDenied: () => void;
  onClose: () => void;
}) {
  const video = useRef<HTMLVideoElement>(null);
  const read = useEffectEvent(onRead);
  const denied = useEffectEvent(onDenied);
  useEffect(() => {
    let stopped = false;
    let stream: MediaStream | undefined;
    let timer: number | undefined;
    const release = () => stream?.getTracks().forEach((track) => track.stop());
    async function scan(detector: Detector, frame: HTMLVideoElement): Promise<void> {
      if (stopped) return;
      const cards = await detector.detect(frame);
      if (stopped) return;
      // Two cards in view could be either student, so only a single one counts.
      const code = cards.length === 1 ? scannedCode(cards[0]?.rawValue) : undefined;
      if (code) read(code);
      else timer = window.setTimeout(() => void scan(detector, frame).catch(fail), 200);
    }
    function fail() {
      if (!stopped) denied();
    }
    async function start() {
      const [camera, detector] = await Promise.all([
        navigator.mediaDevices.getUserMedia({
          video: { facingMode: { ideal: "environment" } },
          audio: false,
        }),
        qrDetector(),
      ]);
      stream = camera;
      const preview = video.current;
      if (stopped || !preview) {
        release();
        return;
      }
      preview.srcObject = camera;
      await preview.play();
      await scan(detector, preview);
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
        aria-label={m.teller_scan()}
        className="aspect-4/3 max-h-80 w-full rounded-lg bg-subtle object-cover"
      />
      <Button type="button" onClick={onClose}>
        <XIcon />
        {m.teller_camera_close()}
      </Button>
    </div>
  );
}
