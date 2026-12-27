import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { BrandMark } from "@cendekia/ui/components/brand-mark";
import { cn } from "@cendekia/ui/lib/utils";
import { LockClosedIcon, WifiIcon } from "@heroicons/react/24/outline";
import { useEffect, useMemo, useState, type ReactNode } from "react";

import { demoFamilyData } from "../hooks/demo-family";
import { canPay, qrCells, type StudentCard } from "../model/family-repository";

const CODE_TTL = 60;
const QR_SIZE = 21;

/** Counts down to the next code while the back is showing, then draws a new one. */
function useRotatingCode(running: boolean) {
  const [seed, setSeed] = useState(1);
  const [left, setLeft] = useState(CODE_TTL);

  useEffect(() => {
    if (!running) return undefined;
    const timer = setInterval(() => {
      setLeft((seconds) => {
        if (seconds > 1) return seconds - 1;
        setSeed((current) => current + 1);
        return CODE_TTL;
      });
    }, 1000);
    return () => clearInterval(timer);
  }, [running]);

  return { seed, left };
}

function Pair({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex min-w-0 flex-col gap-0.5">
      <span className="text-xs text-white/55">{label}</span>
      <span className="truncate text-xs font-medium text-white tabular @xs:text-sm">{value}</span>
    </div>
  );
}

function Face({ className, children }: { className?: string; children: ReactNode }) {
  return (
    <div
      className={cn(
        "absolute inset-0 flex flex-col overflow-hidden rounded-2xl bg-card-face p-4 text-white shadow-card-face backface-hidden @xs:p-6",
        className,
      )}
    >
      {children}
    </div>
  );
}

export function cardStatusLabel(status: StudentCard["status"]) {
  return status === "Aktif"
    ? m.portal_active()
    : status === "Dibekukan"
      ? m.portal_frozen()
      : m.portal_blocked();
}

function StatusOverlay({ status }: { status: StudentCard["status"] }) {
  return (
    <span className="absolute top-12 right-4 inline-flex items-center gap-1.5 rounded-full bg-white/12 px-2.5 py-1 text-xs font-medium text-white ring-1 ring-white/20 @xs:top-14 @xs:right-6">
      <LockClosedIcon className="size-3.5" aria-hidden />
      {cardStatusLabel(status)}
    </span>
  );
}

/**
 * The savings card as the student holds it: a physical card in ID-1 proportions. The front carries
 * who it belongs to; the back carries the payment code, which changes every minute. A frozen or
 * blocked card loses its colour and its code.
 */
export function SchoolCard({
  card,
  side,
  className,
}: {
  card: StudentCard;
  side: "front" | "back";
  className?: string;
}) {
  const off = !canPay(card, demoFamilyData().child.canteen.today);
  const { seed, left } = useRotatingCode(side === "back" && !off);
  const filledRects = useMemo(() => {
    const matrix = qrCells(seed, QR_SIZE);
    const rects: { key: string; x: number; y: number }[] = [];
    for (let i = 0; i < matrix.length; i++) {
      if (!matrix[i]) continue;
      const x = i % QR_SIZE;
      const y = Math.floor(i / QR_SIZE);
      rects.push({ key: `${String(x)}-${String(y)}`, x, y });
    }
    return rects;
  }, [seed]);

  return (
    <div className={cn("@container w-full perspective-distant", className)}>
      <div
        className={cn(
          "relative aspect-8/5 w-full transition duration-700 ease-out-quint transform-3d",
          side === "back" && "rotate-y-180",
          off && "grayscale",
        )}
      >
        <Face>
          <div className="flex items-center gap-2">
            <span className="shrink-0 text-white">
              <BrandMark className="size-5" />
            </span>
            <span className="min-w-0 flex-1 truncate text-sm font-medium">{card.school}</span>
            <WifiIcon
              className="size-5 shrink-0 rotate-90 text-white/60"
              aria-label={m.portal_contactless()}
            />
          </div>
          <div className="mt-auto flex items-end gap-4">
            <div className="flex min-w-0 flex-1 flex-col">
              <span className="truncate text-lg font-semibold tracking-tight @xs:text-2xl">
                {card.holder}
              </span>
              <span className="mt-1 text-sm text-white/70 tabular @xs:text-base">
                {card.number}
              </span>
              <div className="mt-3 grid grid-cols-3 gap-3 @xs:mt-5">
                <Pair label={m.portal_class()} value={card.classCode} />
                <Pair label="NIS" value={card.nis} />
                <Pair label={m.portal_valid_until()} value={card.validUntil} />
              </div>
            </div>
            <span className="hidden shrink-0 rounded-full ring-2 ring-white/20 @sm:inline-flex">
              <Avatar name={card.holder} size="xl" />
            </span>
          </div>
          {card.status !== "Aktif" && <StatusOverlay status={card.status} />}
        </Face>

        <Face className="rotate-y-180">
          <div className="flex min-h-0 flex-1 items-center gap-4 @xs:gap-6">
            <div className="grid aspect-square h-full max-h-full place-items-center rounded-xl bg-white p-2 @xs:p-3">
              {off ? (
                <LockClosedIcon className="size-8 text-ink/40" aria-hidden />
              ) : (
                <svg
                  viewBox={`0 0 ${String(QR_SIZE)} ${String(QR_SIZE)}`}
                  className="size-full text-ink"
                  aria-label={m.portal_card_payment_code()}
                >
                  <title>{m.portal_card_payment_code()}</title>
                  <rect width={QR_SIZE} height={QR_SIZE} className="fill-white" />
                  {filledRects.map((rect) => (
                    <rect
                      key={rect.key}
                      x={rect.x}
                      y={rect.y}
                      width={1}
                      height={1}
                      fill="currentColor"
                    />
                  ))}
                </svg>
              )}
            </div>
            <div className="flex min-w-0 flex-1 flex-col gap-1">
              <span className="text-sm font-medium @xs:text-base">
                {off ? m.portal_payment_code_disabled() : m.portal_scan_to_pay()}
              </span>
              <span className="text-xs text-white/60 tabular @xs:text-sm">
                {off
                  ? m.portal_no_payment()
                  : m.portal_countdown({
                      time: `${Math.floor(left / 60)}:${String(left % 60).padStart(2, "0")}`,
                    })}
              </span>
              <span className="mt-auto pt-3 text-xs text-white/60 tabular @xs:text-sm">
                {card.number}
              </span>
            </div>
          </div>
        </Face>
      </div>
    </div>
  );
}
