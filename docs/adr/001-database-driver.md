# ADR 001: Use pgx with Parameterized SQL Instead of an ORM

## Status
Accepted (2026-12-02)

## Context
SentinelAI requires fast event writes, time-window aggregation queries, and strict protection against SQL injection on PostgreSQL.

## Decision
Use `github.com/jackc/pgx/v5` (`pgxpool`) with explicit parameterized SQL queries instead of an ORM like GORM.

## Consequences
- Direct control over SQL queries, composite indexes, and `EXPLAIN ANALYZE` tuning.
- Native support for PostgreSQL types (`INET`, `JSONB`, `TIMESTAMPTZ`) and connection pooling without reflection overhead.
- Slightly more boilerplate when scanning database rows into Go structs, which is acceptable for a small, performance-focused schema.