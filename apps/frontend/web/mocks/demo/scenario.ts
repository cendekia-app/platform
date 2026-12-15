import { ListUnitLevelsResponse } from "@cendekia/contracts/org";
import { z } from "zod";

import scenarioFile from "./scenario.json";

/** A unit level code, as the levels endpoint lists it (spec 0004). */
const UnitLevel = ListUnitLevelsResponse.shape.items.element.shape.code;

/** An entitlement key (spec 0006): a module's manifest name, or core for the foundation-kind modules. */
const ModuleKey = z.string().regex(/^[a-z][a-z0-9]{1,30}$/);

const UnitScenario = z
  .object({
    /** Tells the units of one tenant apart, and seeds that unit's records. */
    key: z.string().regex(/^[a-z]+$/),
    name: z.string().min(1),
    level: UnitLevel,
    students: z.int().positive(),
    staff: z.int().positive(),
    /** Every module the unit is entitled to, with the features switched on inside it ([] when it has none). */
    modules: z.record(ModuleKey, z.array(z.string().regex(/^[a-z][a-z0-9_]*$/))),
    gradeLevels: z
      .array(z.object({ name: z.string().min(1), classGroups: z.array(z.string().min(1)).min(1) }))
      .min(1),
  })
  .refine((u) => "core" in u.modules, { message: "every unit has core" })
  // Staff are a principal, a treasurer and teachers; each class group needs a teacher as its homeroom.
  .refine((u) => u.staff >= 2 + u.gradeLevels.flatMap((g) => g.classGroups).length, {
    message: "every class group needs its own homeroom teacher",
  });

const TenantScenario = z.object({
  id: z.string().regex(/^[a-z][a-z-]*$/),
  /** Fixed, so every load and every seeder builds the same records. */
  seed: z.int().nonnegative(),
  /** The yayasan, or null for a school that stands alone. */
  foundation: z.string().min(1).nullable(),
  /** A paid agreement, or an uji coba (trial). */
  agreement: z.enum(["paid", "trial"]),
  units: z.array(UnitScenario).min(1),
});

const Scenario = z.object({
  schoolYear: z.string().regex(/^\d{4}\/\d{4}$/),
  tenants: z.array(TenantScenario).min(1),
});

export type TenantScenario = z.infer<typeof TenantScenario>;
export type UnitScenario = z.infer<typeof UnitScenario>;

/** The demo tenants as scenario.json describes them, checked once when the demo loads. */
export const scenario = Scenario.parse(scenarioFile);
