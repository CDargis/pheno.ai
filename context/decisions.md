# Pheno.ai — Decisions

## Neon (serverless Postgres) over DynamoDB
The lineage graph requires recursive ancestor traversal and the insight engine needs real aggregate
queries. DynamoDB single-table would require denormalizing the full ancestor set onto each strain
and pushing all analytical work into application memory. Neon gives recursive CTEs for graph
traversal, real SQL aggregation for insights, scales to zero like Lambda, and has a built-in
connection pooler that solves the Lambda/Postgres connection problem.

## Lambda for compute
Scales to zero, low cost at early traffic, clean pairing with Neon. Serverless vs self-hosted
not fully resolved but Lambda is the starting point.

## Fixed outcome dimensions, not EAV
A key-value table for outcomes (dimension, score) would require pivoting on every insight query.
Fixed columns are directly aggregatable. If a new dimension is needed, it's a migration — acceptable
given that the dimension set was designed to be comprehensive upfront.

## Energy as a single axis (sedated ↔ energetic)
Sedated and energetic are mutually exclusive in user experience. A single 0–10 scale (0 = fully
sedated, 10 = very energetic) is simpler to score and query than two separate dimensions.

## Lineage stored as adjacency list (DAG)
Parent/child pairs with BFS traversal at query time. Cannabis genetics is a directed acyclic graph —
a strain can appear multiple times in an ancestry tree via different paths. The recommendation
algorithm uses minimum depth per ancestor (not cumulative) so a strain appearing via two paths
scores once at its shortest distance.

## Recommendation algorithm: ancestry overlap with depth weighting
Score = sum(1 / (depthInCandidate + depthInUserStrain)) per shared ancestor.
Closer shared ancestors score higher than distant ones. No ML required — deterministic,
explainable, works on sparse personal data from day one.

## Claude API for strain/product enrichment — one-time, cached
Claude is used to resolve fuzzy strain names and build out lineage, cannabinoid profiles,
family tags, and aliases. This happens once per strain/product record and is cached forever
in the database. Claude is not called for ongoing inference or insight generation.

## Three-tier product resolution
SessionStrain resolves against (1) a canonical strain, (2) a canonical manufactured product,
or (3) a freeform product name. Each tier gives progressively less insight but no session is
lost. Tier 3 accepts user-supplied cannabinoid data from the label.

## Outcome dimensions include cannabinoids
Storing THC/CBD/CBG/CBN/CBGA on both strains and products (and as user-supplied data on tier 3
sessions) opens up cannabinoid-based pattern analysis without requiring lineage data.

## Auth — Google OAuth via Cognito
Google sign-in via AWS Cognito User Pool with Google as a federated identity provider.
Keeps auth in the AWS ecosystem, no third-party auth service dependency.
Not yet implemented.

## Local dev port — 8090
Port 8080 is occupied on the dev machine. Backend runs on 8090 locally.

## Strain seed corpus from Kaggle dataset
~8,910 strain names sourced from a seed bank dataset used for name canonicalization only.
Lineage data in the dataset is unreliable (many placeholder entries). Real lineage is built
via Claude enrichment, prioritized by what users actually log.
