-- Initializes two isolated databases inside the single Postgres instance:
--   1. qel       -> Vault objects, conversations, messages, briefs, dream_runs
--   2. hindsight -> Hindsight memory bank tables + pgvector

CREATE EXTENSION IF NOT EXISTS vector;

CREATE DATABASE hindsight;
\connect hindsight;
CREATE EXTENSION IF NOT EXISTS vector;
