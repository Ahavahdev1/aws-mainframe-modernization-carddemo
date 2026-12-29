# AWS CardDemo — Modernized Go Core (Zero-LLM Engine)

This directory contains the fully transpiled and verified Go implementation of the AWS CardDemo batch and IMS programs, transpiled from IBM z/OS COBOL using the MEA v9 deterministic engine.

## Highlights
- 100% Zero-LLM Determinism via AST transformations.
- Exact Fixed-Point Arithmetic using rational evaluation (*big.Rat).
- Zoned Decimal Overpunch Codec for mainframe signed fields.
- Hierarchical IMS DL/I Engine (CBLTDLI) in-memory simulation.

## How to Reproduce
cd modernized-go
go run run_pipeline.go
