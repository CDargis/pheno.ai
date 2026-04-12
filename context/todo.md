# Pheno.ai — Todo

## Done

- [x] Data model designed and documented
- [x] Neon project provisioned (aws-us-east-1, Postgres 17)
- [x] Full DB schema migrated — all tables, constraints, and indexes in place
- [x] Go backend scaffolded — domain models, repository interfaces, store implementations
- [x] HTTP layer wired — sessions, strains, outcomes endpoints
- [x] Server runs locally on port 8090, connects to Neon

## Immediate Next Steps

- [ ] Add `.env` file for local DATABASE_URL (gitignored)
- [ ] Scaffold Angular frontend shell
- [ ] Product HTTP handlers (mirrors session/strain handlers)
- [ ] Auth — Google OAuth via Cognito (decided, not started)

## Open Questions

- Frontend hosting — S3/CloudFront likely, not decided
- CDK stack structure — deferred until hosting is finalized
- Strain enrichment worker — Lambda scheduled function vs triggered async job
- Matrix view — deprioritized; original use case was specific to flower+gummy combos,
  needs rethinking for a more generic multi-method experience

## Backlog

- Claude enrichment pipeline for strains and products
- Kaggle dataset import / strain name corpus seeding
- Lineage visualization (tree view)
- Insight engine
- Recommendation algorithm implementation
- Dispensary menu integration (stretch)
