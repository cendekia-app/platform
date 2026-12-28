import { createContext, useContext } from "react";

/** The signed-in staff member, for the menu that shows who is working and lets them leave. */
export interface ConsoleAccount {
  name: string;
  email: string;
  manage: () => void;
  leave: () => void;
}

export const AccountContext = createContext<ConsoleAccount | null>(null);
/** Null on a laptop without a Clerk key, where there is no one to sign out. */
export const useAccount = () => useContext(AccountContext);
