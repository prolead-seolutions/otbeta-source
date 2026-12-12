# OT Beta — CDI Audit & Compliant Query Automation Platform

A **Clean Architecture** Clinical Documentation Integrity (CDI) platform built with **Go + GORM** (backend) and **Angular** (frontend, strictly using external `.html` templates and `.scss` stylesheets), governed by the **FY 2027 ICD-10-CM Official Guidelines for Coding and Reporting** (effective October 1, 2026 – September 30, 2027) and **AHIMA/ACDIS Compliant Query Standards**.

## Architecture Overview
- **Documentation & Plan:** [docs/PROJECT_ANALYSIS_AND_IMPLEMENTATION_PLAN.md](./docs/PROJECT_ANALYSIS_AND_IMPLEMENTATION_PLAN.md)
- **Backend (`backend/`):** Go Clean Architecture (`domain` → `usecase` → `infrastructure/persistence/gorm` + `adapter/http`) with SQLite (default) or PostgreSQL via GORM, an 11-stage CDI Rules Pipeline, AHIMA/ACDIS Compliance Firewall, and 12 seeded FY 2027 rules.
- **Frontend (`frontend/`):** Angular 18 Standalone Clean Architecture (`core/domain` → `core/application` → `infrastructure/http` → `presentation/features`) with strict external `.html` and `.scss` files (no inline HTML or CSS).

## Running Locally

### Prerequisites
- Go 1.22+
- Node.js 20+ & npm (`@angular/cli` 18+)

### 1. Start Go + GORM Backend
```bash
cd backend
go mod tidy
go test ./...
go run ./cmd/api
```
Defaults to SQLite (`cdi_platform.db`) on `:6250`. Override with `CDI_DB_DRIVER=postgres` and `CDI_DB_DSN="..."` for PostgreSQL.

### 2. Start Angular Frontend
```bash
cd frontend
npm install
npm start
```
Open `http://localhost:4200`.
# otbeta-source
