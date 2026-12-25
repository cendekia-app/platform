export const scoped = (unit: string) => ({
  headers: { "X-Unit-ID": unit },
  cache: "no-store" as const,
});
