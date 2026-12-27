import { type ReactNode, useSyncExternalStore } from "react";

/** What a test says Clerk knows; kept in sessionStorage so it outlives a reload. */
interface Fake {
  session: number | null;
  twoFactorEnabled: boolean;
}

const key = "fake-clerk";
const listeners = new Set<() => void>();
const read = () => sessionStorage.getItem(key) ?? '{"session":null,"twoFactorEnabled":true}';
const update = (change: Partial<Fake>) => {
  sessionStorage.setItem(key, JSON.stringify({ ...(JSON.parse(read()) as Fake), ...change }));
  for (const listener of listeners) listener();
};
const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};
const useFake = () => JSON.parse(useSyncExternalStore(subscribe, read)) as Fake;

const clerk = {
  openUserProfile: () => update({ twoFactorEnabled: true }),
  signOut: async () => update({ session: null }),
};
const person = {
  fullName: "Nadia Contoh",
  primaryEmailAddress: { emailAddress: "nadia@example.test" },
};

export const getToken = async () => `session-${(JSON.parse(read()) as Fake).session}`;
export const useClerk = () => clerk;
export const useUser = () => ({ user: { ...person, ...useFake() } });
export const useAuth = () => {
  const { session } = useFake();
  return { isLoaded: true, isSignedIn: session !== null, sessionId: session };
};
export const ClerkProvider = ({ children }: { children: ReactNode }) => children;
export const SignIn = () => (
  <button type="button" onClick={() => update({ session: Date.now() })}>
    Masuk dengan akun uji
  </button>
);
