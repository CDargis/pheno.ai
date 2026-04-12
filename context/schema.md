# Pheno.ai — Schema

## Cannabinoid Profiles

```typescript
// Percentages — for flower, concentrate, or label data
interface CannabinoidProfile {
  thcPercent: number | null;    // delta-9 THC
  cbdPercent: number | null;
  cbgPercent: number | null;
  cbnPercent: number | null;
  cbgaPercent: number | null;
}

// Per-unit mg — for edibles and manufactured products
interface CannabinoidProfileMg {
  thcMg: number | null;
  cbdMg: number | null;
  cbgMg: number | null;
  cbnMg: number | null;
  cbgaMg: number | null;
}
```

## Users

```typescript
interface User {
  id: string;         // UUID
  createdAt: Date;
  // auth fields TBD
}
```

## Strains

```typescript
interface Strain {
  id: string;
  canonicalName: string;
  aliases: string[];                        // alternate names and spellings
  indicaSativaRatio: number | null;         // 0.0 = pure sativa, 1.0 = pure indica
  familyTags: string[];                     // ["GSC/Cookies", "Grape Pie", "Chemdawg"]
  cannabinoids: CannabinoidProfile;
  enrichmentStatus: 'pending' | 'complete' | 'failed';
  enrichedAt: Date | null;
  createdAt: Date;
}

// Adjacency list — one row per parent relationship
// Cannabis genetics is a DAG: a strain can appear multiple times in an ancestry tree
interface StrainLineage {
  childStrainId: string;
  parentStrainId: string;
  position: 1 | 2;              // maternal / paternal — cosmetic only
}
```

## Products

```typescript
// Manufactured products: gummies, edibles, vape carts, etc.
interface Product {
  id: string;
  manufacturer: string;                     // "Wana", "Kiva", "Wyld"
  productName: string;                      // "Sour Gummies Blueberry Indica"
  productType: 'indica' | 'sativa' | 'hybrid' | 'cbd' | null;
  cannabinoidsPerUnit: CannabinoidProfileMg;
  enrichmentStatus: 'pending' | 'complete' | 'failed';
  createdAt: Date;
}

// Zero rows = unknown genetics
// One row = single-strain product (full lineage via that strain)
// Multiple rows = blend (union of ancestor sets)
interface ProductStrain {
  productId: string;
  strainId: string;
  note: string | null;                      // "primary", "dominant", etc.
}
```

## Sessions

```typescript
interface Session {
  id: string;
  userId: string;
  notes: string | null;
  sessionAt: Date;
  durationMinutes: number | null;           // how long effects lasted
  createdAt: Date;
}

type ConsumptionMethod =
  | 'dry_herb_vape'     // vaporized flower, not combusted
  | 'flower'            // combusted — bowl, joint, blunt
  | 'infused_flower'    // infused pre-roll, caviar joint, etc.
  | 'vape'              // concentrate/oil cartridge
  | 'gummy'
  | 'edible'            // other edibles: chocolate, beverage, etc.
  | 'tincture'
  | 'concentrate'       // dab, wax, shatter
  | 'topical';

// One row per strain/product in the session
// Supports combos: multiple rows per session with different strains, methods, or both
// Resolution tiers — use the highest tier available:
//   Tier 1: strainId — known strain, full lineage available
//   Tier 2: productId — known manufactured product, lineage via ProductStrain
//   Tier 3: productName — unclassified, no lineage, user-supplied cannabinoid data only
interface SessionStrain {
  sessionId: string;

  // Resolution tiers (at least one must be set)
  strainId: string | null;          // tier 1
  productId: string | null;         // tier 2
  productName: string | null;       // tier 3 — freeform, unclassified

  // Tier 3 only — whatever is on the label
  cannabinoidPercents: CannabinoidProfile | null;
  cannabinoidMg: CannabinoidProfileMg | null;

  method: ConsumptionMethod;
  dose: string | null;              // freeform; for known products with mg, use unit count
}
```

## Outcomes

```typescript
// One row per session. All dimensions nullable — user scores what's relevant.
interface Outcome {
  sessionId: string;

  // Relief
  painRelief: number | null;        // 0–10
  anxietyRelief: number | null;
  stressRelief: number | null;
  nauseaRelief: number | null;

  // Mental / mood
  euphoria: number | null;
  mood: number | null;
  focus: number | null;
  creativity: number | null;

  // Energy — single axis (0 = fully sedated, 10 = very energetic)
  energy: number | null;

  // Sleep
  sleepOnset: number | null;
  sleepQuality: number | null;

  // Other
  couchLock: number | null;         // favorable — body heaviness/relaxation
  appetite: number | null;

  // Adverse
  paranoia: number | null;
  dryMouth: number | null;
}
```
