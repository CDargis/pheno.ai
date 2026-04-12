# Pheno.ai — Overview

## What It Is
A multi-user cannabis strain outcome tracker aimed at medical users and chronic condition patients
who want to make data-driven decisions about their consumption. The core differentiator is
**lineage-based recommendations** — not crowd sentiment, but personal outcome history traced through
strain genetics to surface new strains worth trying.

## The Problem It Solves
Most strain tracking tools are review-based and vague. Pheno.ai is personal and clinical: it tracks
*your* outcomes across sessions, then uses the genetic lineage of strains that worked for you to
recommend new ones at the dispensary. Walking in with a known lineage fingerprint turns an
overwhelming menu into a navigable one.

## Current Status
Planning phase. Data model defined. Stack selected. No code written yet.

## Core Concepts
- **Sessions** — primary data unit. Captures what was consumed, how, and what happened.
- **Strains** — canonical records with lineage graph. Enriched via Claude API (one-time, cached).
- **Products** — manufactured goods (gummies, edibles, vapes) with cannabinoid profiles and
  optional strain links.
- **Outcomes** — fixed-dimension scores per session across relief, mental, energy, sleep, and
  adverse categories.
- **Lineage graph** — DAG of parent/child strain relationships. Powers the recommendation
  algorithm via ancestry overlap scoring.
- **Insights** — patterns derived from session history. Cross-dimension, cross-method, time-of-day.

## Users
Multi-user. Session data is private. Cross-user signal is anonymized and aggregated for insights
and recommendations.
