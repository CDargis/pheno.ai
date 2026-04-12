# Pheno.ai — Architecture

## Stack
| Layer | Technology |
|---|---|
| Frontend | Angular |
| Backend | Go (REST API) |
| Database | Neon (serverless Postgres) |
| Compute | AWS Lambda |
| Infrastructure | AWS CDK (TypeScript) |
| Strain/product enrichment | Claude API (one-time lookup, cached) |

## High-Level Components

### Frontend (Angular)
- Session logging UI
- Strain/product search with resolution feedback
- Outcome scoring interface
- Lineage tree visualization
- Insight and recommendation views

### Backend (Go REST API)
- Domain-driven structure: sessions, strains, products, outcomes, insights
- Repository interfaces for all data access — storage layer is swappable
- Strain/product canonicalization pipeline (fuzzy input → resolved record)
- Lineage traversal and similarity scoring for recommendations
- Background enrichment queue (Claude API calls for new strains/products)

### Data (Neon — serverless Postgres)
- Relational model with recursive CTEs for lineage graph traversal
- Strain lineage stored as adjacency list (parent/child pairs)
- All session data private per user; aggregated cross-user data anonymized
- Neon's built-in connection pooler handles Lambda connection limits

### Enrichment Pipeline
- New strain or product enters with `enrichmentStatus: pending`
- Background worker calls Claude API with web search to resolve lineage,
  cannabinoid profile, family tags, and aliases
- Record updated to `complete` or `failed`
- One-time per record — results cached forever in the database

### Strain Seed Data
- Kaggle dataset (~8,910 strains) used as name corpus for canonicalization
- Lineage data does not come from this dataset (quality too low)
- Lineage built via Claude enrichment, prioritizing strains users actually log

## Recommendation Algorithm
1. Fetch full ancestor set for each strain the user has scored, with BFS depth per ancestor
2. For a candidate strain, fetch its ancestor set with depths
3. Find shared ancestors between candidate and user's high-scoring strains
4. Score: `sum(1 / (depthInCandidate + depthInUserStrain))` per shared ancestor
5. Use minimum depth per ancestor (DAG — same ancestor via multiple paths scores once)
6. Rank candidates by score

## Hosting
- AWS Lambda for compute (scales to zero, low cost at early traffic)
- Neon for Postgres (scales to zero, built-in pooler, solid free tier)
- CDK for all infrastructure definition
- Architecture between fully serverless and self-hosted still TBD for specifics

## Not Yet Designed
- Auth
- Frontend hosting (S3/CloudFront likely)
- CDK stack structure
- CI/CD
