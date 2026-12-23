import type { components } from "./schema";

export type Health = components["schemas"]["Health"];

/** GET /api/healthz */
export const getHealthz = async (
  fetchFn: typeof fetch = fetch,
): Promise<Health> => {
  const res = await fetchFn("/api/healthz");
  if (res.status !== 200 && res.status !== 503) {
    throw new Error(`healthz: unexpected HTTP ${res.status}`);
  }
  return (await res.json()) as Health;
};
