import { createContext, useContext } from "react";

/**
 * Runs an action that hands over a whole school's data. When the server asks who is there again, the identity provider
 * asks the person and repeats the action once. Rejects with `ProofCancelled` when the person closes that question.
 */
export type WithProof = <T>(action: () => Promise<T>) => Promise<T>;

export class ProofCancelled extends Error {}

/** Without a sign-in provider (demo and tests) the action runs as it is, and the server still decides. */
const plain: WithProof = (action) => action();

const ProofContext = createContext<WithProof>(plain);

export const ProofProvider = ProofContext.Provider;

export const useWithProof = () => useContext(ProofContext);
