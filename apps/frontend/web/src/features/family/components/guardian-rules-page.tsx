import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Block, Page } from "@cendekia/ui/components/page";
import { Switch } from "@cendekia/ui/components/switch";
import { cn } from "@cendekia/ui/lib/utils";
import {
  AdjustmentsHorizontalIcon,
  BellIcon,
  CreditCardIcon,
  ShoppingBagIcon,
} from "@heroicons/react/24/outline";
import { useMemo, useState, type ReactNode } from "react";
import { toast } from "sonner";

import { demoFamilyData, useFamilyState } from "../hooks/demo-family";
import type { CardStatus, ChildProfile, StudentCard } from "../model/family-repository";
import { ChildHeader } from "./child-header";
import { FamilyLiveGate } from "./family-live-gate";
import { SchoolCard, cardStatusLabel } from "./school-card";

const LIMIT_STEPS = [5_000, 10_000, 15_000];
const CARD_TONE: Record<CardStatus, BadgeTone> = {
  Aktif: "success",
  Dibekukan: "warning",
  Diblokir: "danger",
};

const SHOPPING_ICON = <ShoppingBagIcon />;
const BELL_ICON = <BellIcon />;
const CARD_ICON = <CreditCardIcon />;
const ADJUST_ICON = <AdjustmentsHorizontalIcon />;

function RuleRow({
  title,
  description,
  children,
}: {
  title: string;
  description?: string;
  children?: ReactNode;
}) {
  return (
    <div className="flex items-center justify-between gap-4 py-3">
      <div className="min-w-0 flex-1">
        <div className="text-sm font-medium text-foreground">{title}</div>
        {description && <div className="text-xs text-muted-foreground">{description}</div>}
      </div>
      {children}
    </div>
  );
}

/** What the guardian controls: the daily canteen limit, notifications, card status, and PIN rules. */
export function GuardianRulesPage({ unitName }: { unitName?: string | null }) {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_child_card()} />;
  }
  return <GuardianRulesView unitName={unitName} />;
}

export function GuardianRulesView({ unitName }: { unitName?: string | null }) {
  const { child } = demoFamilyData(unitName);
  const { card, repo } = useFamilyState(unitName);
  const [blockOpen, setBlockOpen] = useState(false);

  const confirmBlock = () => {
    setBlockOpen(false);
    repo.update({ status: "Diblokir" }, m.portal_blocked_the_card());
    toast.success(m.portal_card_blocked(), {
      description: m.portal_reprint_notice(),
    });
  };

  return (
    <Page>
      <Block className="mb-2">
        <ChildHeader child={child} subtitle={m.family_rules_subtitle()} />
      </Block>
      <Block className="grid gap-3 @4xl:grid-cols-2">
        <GuardianCanteenStack child={child} initialLimit={card.limit} />
        <GuardianCardStack card={card} onRequestBlock={() => setBlockOpen(true)} />
      </Block>

      <Dialog open={blockOpen} onOpenChange={setBlockOpen}>
        <DialogContent size="sm">
          <DialogHeader>
            <DialogTitle>{m.portal_block_prompt({ name: child.name })}</DialogTitle>
            <DialogDescription>{m.portal_blocked_hint()}</DialogDescription>
          </DialogHeader>
          <DialogBody>
            <p className="text-sm text-muted-foreground">
              {m.portal_card_number()} {card.number}.
            </p>
          </DialogBody>
          <DialogFooter>
            <Button variant="ghost" onClick={() => setBlockOpen(false)}>
              {m.family_cancel()}
            </Button>
            <Button variant="danger" onClick={confirmBlock}>
              {m.family_card_block()}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </Page>
  );
}

function GuardianCanteenStack({
  child,
  initialLimit,
}: {
  child: ChildProfile;
  initialLimit: number;
}) {
  const [limit, setLimit] = useState(initialLimit);
  const { card, repo } = useFamilyState();
  const [canteen, setCanteen] = useState(card.canteenAllowed);
  const [lowAlert, setLowAlert] = useState(true);
  const [dailyAlert, setDailyAlert] = useState(false);

  const saveLimit = () => {
    repo.update(
      { limit, canteenAllowed: canteen },
      m.portal_limit_change({ amount: formatRupiah(limit) }),
    );
    toast.success(m.portal_spending_limit_saved(), {
      description: m.portal_limit_saved({ amount: formatRupiah(limit) }),
    });
  };

  return (
    <div className="flex flex-col gap-3">
      <Card>
        <CardHeader
          icon={SHOPPING_ICON}
          title={m.portal_canteen_spending()}
          description={m.portal_school_limit({ amount: formatRupiah(child.canteen.schoolLimit) })}
        />
        <div className="flex flex-col gap-4 p-4">
          <RuleRow
            title={m.portal_allow_card_payments()}
            description={m.portal_cash({ name: child.name })}
          >
            <Switch
              checked={canteen}
              onCheckedChange={setCanteen}
              aria-label={m.portal_canteen()}
            />
          </RuleRow>
          <div className={cn("flex flex-col gap-2", !canteen && "opacity-50")}>
            <span className="text-sm text-foreground">{m.portal_daily_limit()}</span>
            <div className="grid grid-cols-3 gap-2">
              {LIMIT_STEPS.map((amount) => (
                <button
                  key={amount}
                  type="button"
                  disabled={!canteen}
                  onClick={() => setLimit(amount)}
                  className={cn(
                    "rounded-lg py-2.5 text-sm tabular transition-colors",
                    limit === amount
                      ? "bg-card text-foreground shadow-focus"
                      : "bg-subtle text-muted-foreground ring-hairline hover:text-foreground",
                  )}
                >
                  {formatRupiah(amount)}
                </button>
              ))}
            </div>
            <span className="text-xs text-muted-foreground">
              {m.portal_allowance_avg({
                name: child.name,
                amount: formatRupiah(child.canteen.today),
              })}
            </span>
          </div>
        </div>
        <CardFooter actions>
          <Button variant="primary" className="ml-auto" onClick={saveLimit}>
            {m.family_card_save_limit()}
          </Button>
        </CardFooter>
      </Card>

      <Card className="flex-1">
        <CardHeader icon={BELL_ICON} title={m.portal_my_notifications()} />
        <div className="divide-y px-4">
          <RuleRow
            title={m.portal_low({ amount: formatRupiah(25000) })}
            description={m.portal_via_whatsapp()}
          >
            <Switch
              checked={lowAlert}
              onCheckedChange={setLowAlert}
              aria-label={m.portal_low_balance()}
            />
          </RuleRow>
          <RuleRow
            title={m.portal_every_canteen_transaction()}
            description={m.portal_one_or_two_messages_per()}
          >
            <Switch
              checked={dailyAlert}
              onCheckedChange={setDailyAlert}
              aria-label={m.portal_canteen_transactions()}
            />
          </RuleRow>
        </div>
      </Card>
    </div>
  );
}

function GuardianCardStack({
  card,
  onRequestBlock,
}: {
  card: StudentCard;
  onRequestBlock: () => void;
}) {
  const { repo } = useFamilyState();
  const cardStatusBadge = useMemo(
    () => <Badge tone={CARD_TONE[card.status]}>{cardStatusLabel(card.status)}</Badge>,
    [card.status],
  );

  return (
    <div className="flex flex-col gap-3">
      <Card>
        <CardHeader
          icon={CARD_ICON}
          title={m.portal_owner({ name: card.holder })}
          actions={cardStatusBadge}
        />
        <div className="flex flex-col items-center gap-3 p-4">
          <SchoolCard card={card} side="front" className="max-w-xs" />
          <span className="text-center text-xs text-muted-foreground">
            {m.portal_block_advice()}
          </span>
        </div>
        <CardFooter actions>
          {card.status !== "Diblokir" && (
            <Button variant="secondary" className="ml-auto" onClick={onRequestBlock}>
              {m.family_card_block()}
            </Button>
          )}
          {card.status === "Dibekukan" && (
            <Button
              variant="secondary"
              className="ml-auto"
              onClick={() => repo.update({ status: "Aktif" }, m.portal_reactivated_the_card())}
            >
              {m.family_card_unfreeze()}
            </Button>
          )}
          {card.status === "Diblokir" && (
            <span className="ml-auto text-sm text-muted-foreground">
              {m.family_card_waiting_reprint()}
            </span>
          )}
        </CardFooter>
      </Card>

      <Card className="flex-1">
        <CardHeader icon={ADJUST_ICON} title={m.portal_deduction_approval()} />
        <div className="divide-y px-4">
          <RuleRow
            title={m.portal_each_deduction_requires_your_pin()}
            description={m.portal_fees_uniforms_books_and_activities()}
          >
            <Switch checked disabled aria-label={m.portal_deduction_approval()} />
          </RuleRow>
          <RuleRow title={m.portal_forgot_pin()} description={m.portal_pin_reset()} />
        </div>
      </Card>
    </div>
  );
}
