import {
  AdjustmentsHorizontalIcon,
  BanknotesIcon,
  BookmarkSquareIcon,
  BookOpenIcon,
  BriefcaseIcon,
  BuildingLibraryIcon,
  BuildingOffice2Icon,
  BuildingStorefrontIcon,
  CalculatorIcon,
  CalendarDaysIcon,
  ChatBubbleLeftRightIcon,
  CheckBadgeIcon,
  ClipboardDocumentListIcon,
  ComputerDesktopIcon,
  CreditCardIcon,
  CubeIcon,
  EnvelopeIcon,
  FaceSmileIcon,
  FingerPrintIcon,
  FolderOpenIcon,
  GiftIcon,
  HeartIcon,
  HomeIcon,
  MegaphoneIcon,
  ShieldCheckIcon,
  TableCellsIcon,
  UserPlusIcon,
  UsersIcon,
  WalletIcon,
} from "@heroicons/react/24/outline";
import * as Solid from "@heroicons/react/24/solid";
import type { ComponentType, SVGProps } from "react";

import { cn } from "../lib/utils";

/** One glyph per module; the same glyph names the module in the rail, the catalogue and the upsell cards. */
export const MODULE_GLYPH = {
  home: HomeIcon,
  academic: BookOpenIcon,
  messages: ChatBubbleLeftRightIcon,
  announce: MegaphoneIcon,
  card: CreditCardIcon,
  school: BuildingLibraryIcon,
  calendar: CalendarDaysIcon,
  gift: GiftIcon,
  shield: ShieldCheckIcon,
  people: UsersIcon,
  wallet: WalletIcon,
  cog: AdjustmentsHorizontalIcon,
  bill: BanknotesIcon,
  form: UserPlusIcon,
  data: TableCellsIcon,
  students: FaceSmileIcon,
  services: FolderOpenIcon,
  quality: CheckBadgeIcon,
  account: CubeIcon,
  hr: BriefcaseIcon,
  register: ClipboardDocumentListIcon,
  learning: ComputerDesktopIcon,
  ledger: CalculatorIcon,
  store: BuildingStorefrontIcon,
  attendance: FingerPrintIcon,
  letters: EnvelopeIcon,
  facilities: BuildingOffice2Icon,
  library: BookmarkSquareIcon,
  health: HeartIcon,
} satisfies Record<string, ComponentType<SVGProps<SVGSVGElement>>>;

export type ModuleGlyph = keyof typeof MODULE_GLYPH;

/** Filled twins of the module glyphs: the active system in the rail switches from outline to solid. */
export const MODULE_GLYPH_SOLID: Record<ModuleGlyph, ComponentType<SVGProps<SVGSVGElement>>> = {
  home: Solid.HomeIcon,
  academic: Solid.BookOpenIcon,
  messages: Solid.ChatBubbleLeftRightIcon,
  announce: Solid.MegaphoneIcon,
  card: Solid.CreditCardIcon,
  school: Solid.BuildingLibraryIcon,
  calendar: Solid.CalendarDaysIcon,
  gift: Solid.GiftIcon,
  shield: Solid.ShieldCheckIcon,
  people: Solid.UsersIcon,
  wallet: Solid.WalletIcon,
  cog: Solid.AdjustmentsHorizontalIcon,
  bill: Solid.BanknotesIcon,
  form: Solid.UserPlusIcon,
  data: Solid.TableCellsIcon,
  students: Solid.FaceSmileIcon,
  services: Solid.FolderOpenIcon,
  quality: Solid.CheckBadgeIcon,
  account: Solid.CubeIcon,
  hr: Solid.BriefcaseIcon,
  register: Solid.ClipboardDocumentListIcon,
  learning: Solid.ComputerDesktopIcon,
  ledger: Solid.CalculatorIcon,
  store: Solid.BuildingStorefrontIcon,
  attendance: Solid.FingerPrintIcon,
  letters: Solid.EnvelopeIcon,
  facilities: Solid.BuildingOffice2Icon,
  library: Solid.BookmarkSquareIcon,
  health: Solid.HeartIcon,
};

const SIZE = {
  sm: "size-7 rounded-xs [&_svg]:size-4",
  md: "size-10 rounded-lg [&_svg]:size-5",
  lg: "size-12 rounded-lg [&_svg]:size-6",
};

/**
 * Module icon: a neutral outline glyph on a raised white tile with a hairline. A module the school has not turned on
 * sits flat on grey.
 */
export function AppIcon({
  glyph,
  icon,
  locked,
  size = "md",
  className,
}: {
  glyph?: ModuleGlyph;
  icon?: ComponentType<SVGProps<SVGSVGElement>>;
  locked?: boolean;
  size?: keyof typeof SIZE;
  className?: string;
}) {
  const Glyph = icon ?? MODULE_GLYPH[glyph ?? "school"];
  return (
    <span
      aria-hidden
      className={cn(
        "grid shrink-0 place-items-center",
        SIZE[size],
        locked
          ? "bg-muted text-faint-foreground ring-hairline"
          : "bg-card text-foreground shadow-raised",
        className,
      )}
    >
      <Glyph />
    </span>
  );
}
