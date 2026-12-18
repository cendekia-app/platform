type AccountSettings = {
  profile: { name?: string; email: string; phone: string; photo: File | null };
  pinChanged: boolean;
  twoStep: boolean;
  otherSession: boolean;
  channel: string;
  muted: string[];
};

type Activity = "saved" | "pin_changed" | "verification" | "ended" | "preferences";
export type Snapshot = AccountSettings & { history: { id: number; action: Activity; at: Date }[] };
export type AccountRepository = {
  read: () => Snapshot;
  save: (patch: Partial<AccountSettings>, action: Activity) => Snapshot;
};
