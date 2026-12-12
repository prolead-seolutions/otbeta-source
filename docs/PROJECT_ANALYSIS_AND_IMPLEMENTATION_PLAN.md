# OT Beta — Clinical Documentation Integrity (CDI) Audit & Compliant Query Automation Platform

## 1. Comprehensive Project Analysis

### 1.1 Source Inputs & Regulatory Foundation
This platform synthesizes three foundational artifacts:

1. **FY 2027 ICD-10-CM Official Guidelines for Coding and Reporting (`CDI Official Guidelines.pdf`)**
   - **Effective Window:** October 1, 2026 – September 30, 2027 (121 pages; approved by AHA, AHIMA, CMS, and NCHS).
   - **Core Compliance Mandates:**
     - **Precedence Rule (Intro, p. 1; Sec. II, p. 108):** Classification conventions, Tabular List, and Alphabetic Index take precedence over guidelines.
     - **Provider Accountability (Intro, p. 1; Sec. I.A.19, p. 12):** Diagnosis code assignment is strictly based on the legally accountable provider's diagnostic statement, *not* unconfirmed clinical criteria inferred by software. Software may surface documentation gaps and query candidates; only the provider establishes diagnoses.
     - **Clinician Exceptions (Sec. I.B.14, pp. 15–16):** BMI, depth of non-pressure chronic ulcers, pressure ulcer stage, coma scale, NIHSS, Chapter 21 SDOH, laterality, blood alcohol level, underimmunization status, and firearm injury intent may be documented by non-provider clinicians, *provided* the provider documents the associated clinical diagnosis (e.g., obesity, pressure ulcer, stroke).
     - **Principal vs. Additional Diagnoses (Sec. II & III, pp. 108–111):** UHDDS definitions require principal diagnosis to reflect the condition established after study chiefly responsible for admission; abnormal lab/imaging findings (Sec. III.B) are *not* coded unless clinical significance is documented or queried; uncertain diagnoses at discharge (Sec. III.C) are coded as if established in inpatient settings.
     - **Present on Admission (Appendix I, pp. 116–121):** Required on inpatient claims; queries are warranted when timing of signs, symptoms, or test results relative to admission is unclear.
     - **High-Impact Chapter Rules Encoded in v1:**
       - *Sepsis / Severe Sepsis / Septic Shock (Sec. I.C.1.d, pp. 23–27):* "Urosepsis" is nonspecific and has no default code (must query); negative/inconclusive blood cultures do not preclude sepsis (query if clinical evidence exists); R65.2* requires causal association between sepsis and acute organ dysfunction (query if relationship is unclear).
       - *Hypertension & Heart Failure (Sec. I.C.9.a, pp. 50–52; I50.*):* Presumed causal linkage (`with` convention) between HTN and heart/CKD unless stated unrelated; Heart Failure requires acuity (acute, chronic, acute-on-chronic) and type (systolic/HFrEF, diastolic/HFpEF, combined) for maximal specificity (Sec. I.B.2).
       - *Acute Respiratory Failure (Sec. I.C.10.b, p. 56):* Subcategory J96.0 / J96.2 requires acuity and hypoxemic vs. hypercapnic specificity plus principal-diagnosis sequencing clarity when paired with another acute condition.
       - *Chronic Kidney Disease (Sec. I.C.14.a, p. 62):* Stage 1–5 (N18.1–N18.5) vs. ESRD (N18.6; ESRD supersedes stage if both documented); kidney transplant status (Z94.0) vs. transplant complication query.
       - *Complications of Care (Sec. I.B.16, pp. 16–17):* Requires documented cause-and-effect relationship between care/procedure and condition; query if unclear.
       - *Borderline Diagnoses (Sec. I.B.17, p. 17) & Laterality (Sec. I.B.13, p. 15):* Clarify borderline conditions and unspecified laterality when clinical documentation permits.

2. **CDI Rules Pipeline & Compliance Architecture (`CDI_Algorythm_12_2_2026.docx`)**
   - **Core Architectural Principle:**
     > `Rules + clinical evidence identify an opportunity → compliance logic validates it → neutral query template drafted → CDI specialist reviews & approves → provider determines diagnosis`
   - **Never:** Autonomous AI/software assigning diagnoses or auto-sending unreviewed/leading queries.
   - **Four Machine-Readable Backend Layers:**
     1. **Universal CDI Rules:** Missing diagnosis, specificity, conflicting documentation, clinical validation, causality, POA timing, complications of care, procedure clarification, active vs. historical condition.
     2. **Disease-Specific Clinical Rules:** Sepsis/Urosepsis, Heart Failure, Acute Respiratory Failure, AKI/CKD, Encephalopathy, Malnutrition, Pneumonia, Anemia, Postoperative Complications.
     3. **Query Generation Rules:** Clinical indicators extracted with provenance, question type (`open_ended`, `multiple_choice`, `yes_no`), permitted response options (always including `"Other (please specify)"` and `"Clinically unable to determine"` per AHIMA/ACDIS practice), prohibited wording, guideline source & effective date.
     4. **Compliance Firewall (Deterministic Guardrails):**
        - Leading-query phrase detection (e.g., `"please confirm patient has sepsis"`, `"to increase reimbursement"`, `"DRG"`, `"MCC"`, `"CC capture"`).
        - Unsupported diagnosis / unsupported option detection (every MC option must trace to chart evidence).
        - Missing escape options (`Other` / `Unable to determine`).
        - Historical-data misuse (flagging resolved/historical conditions without current encounter impact per Sec. III.A).
        - Duplicate query suppression (preventing re-querying an open/answered gap on the same condition).
        - Conflicting evidence routing (`CDI_MANUAL_REVIEW` instead of auto-querying).
        - Insufficient clinical indicator threshold enforcement.

3. **CDI Documentation Audit Form (`CDI_Documentation_Audit_Form_12_2_2026.docx`)**
   - Defines the 14 structured clinical and coding audit domains captured per encounter:
     1. Patient Demographics & Encounter (DOB, Gender, Admission Date/Time, Discharge Date/Time, Patient Status)
     2. Audit Information (Review Date, Auditor, Status)
     3. Emergency Department (Chief Complaint, ED Notes, ED Diagnoses)
     4. History & Physical (H&P, HPI, PMH/PSH, Family/Social History, Physical Exam, Assessment & Plan)
     5. Diagnoses (Admitting, Principal, Secondary, Differential, Discharge, Uncertain/Conflicting)
     6. Laboratory Results (CBC, CMP/BMP, ABG/VBG, Lactate, Troponin/BNP, Cultures & Microbiology, Coagulation, Other Labs & Trends)
     7. Physician Documentation (Daily Progress Notes, Consultations/Specialist Notes, Discharge Summary, Conflicting Documentation)
     8. Medications & Treatments (Home Meds, Inpatient Meds & Indications, Antibiotics, IV Fluids & Vasopressors, Other Treatments & Response)
     9. Surgery & Procedures (Operative Report, Procedure Notes, Complications, Implants/Devices)
     10. Radiology & Imaging (X-ray, CT, MRI, Ultrasound, PET/Nuclear Med, Other Imaging)
     11. Cardiac & Respiratory Diagnostics (EKG, Echocardiogram/EF, Stress Test, Cardiac Cath, O2 Requirements & Baseline, Mechanical Ventilation/BiPAP/CPAP)
     12. Interdisciplinary Documentation (Nutrition/Malnutrition Assessment, Wound Care/Pressure Injury Staging, PT/OT/Speech Therapy)
     13. Clinical Validation (Contradictory Findings, Treatment Alignment)
     14. Physician Query Management & Coding/DRG Final Audit (Documentation Issue, Evidence & Source, Nonleading Query Draft, Query Type, Proposed Principal ICD-10-CM, Working/Final MS-DRG, SOI/ROM, Secondary ICD-10-CM & POA, ICD-10-PCS, CC/MCC Review, Sequencing Rationale, Deficiencies, Recommendations).

---

## 2. Clean Architecture Design

### 2.1 Backend: Go + GORM Clean Architecture (`backend/`)
Strict inward dependency rule: `Adapter / Infrastructure -> Usecase -> Domain` (`domain` has zero external dependencies, not even `gorm` or `net/http`).

```text
backend/
├── .env                                     # Local environment variables (auto-loaded by config.Load)
├── cmd/api/main.go                          # Composition root (DI wiring, HTTP server, graceful shutdown)
├── internal/
│   ├── domain/                              # Pure enterprise entities, enums, domain errors, rule spec value objects
│   │   ├── audit.go                         # CDIAudit, EncounterDemographics, ClinicalSections, CodingAudit, DiagnosisEntry
│   │   ├── rule.go                          # CDIRule, RuleEvaluationResult, RuleOutcome, ClinicalEvidence, ClinicalMetrics
│   │   ├── query.go                         # PhysicianQuery, ComplianceCheckResult, ComplianceViolation, QueryOption, QueryAuditEvent
│   │   ├── guideline.go                     # GuidelineReference (FY2027 ICD-10-CM sections & POA rules)
│   │   ├── coding_validation.go             # CodingValidationReport, CodingValidationIssue
│   │   ├── ai_report.go                     # StructuredExtractionOutput, CDIAuditReport
│   │   └── errors.go                        # Typed domain errors (ErrNotFound, ErrValidation, ErrComplianceBlocked)
│   ├── usecase/                             # Application business rules & outbound repository ports
│   │   ├── ports.go                         # AuditRepository, RuleRepository, QueryRepository, GuidelineRepository, ClinicalAIProvider
│   │   ├── audit_usecase.go                 # Create/Update/Get/List audits, run full CDI pipeline on an audit
│   │   ├── engine_usecase.go                # 11-stage deterministic CDI Rule Evaluation Pipeline
│   │   ├── clinical_parser.go               # Quantitative biomarker extraction (LVEF, Cr/AKI, Lactate, BNP, ABG, BMI)
│   │   ├── coding_validator.go              # FY 2027 ICD-10-CM coding & POA validation
│   │   ├── compliance_firewall.go           # AHIMA/ACDIS & CMS FY2027 Compliance Firewall validator
│   │   ├── phi_redactor.go                  # HIPAA Safe Harbor PHI redaction prior to AI inference
│   │   ├── ai_usecase.go                    # PHI-safe raw text extraction, AI query refinement, audit report synthesis
│   │   ├── query_usecase.go                 # Draft, validate, approve/reject, record physician response
│   │   └── rule_usecase.go                  # Version-controlled CDI rules catalog & guideline inspection
│   ├── infrastructure/                      # External frameworks: GORM, SQLite/Postgres, AI adapters, FY2027 Seed Catalog
│   │   ├── config/config.go                 # .env + env config (port, DB driver, DSN, CORS, AuthMode, AIProvider)
│   │   ├── ai/provider.go                   # MultiProviderAIAdapter (offline, gemini, openai, ollama)
│   │   ├── persistence/gorm/
│   │   │   ├── db.go                        # GORM initializer + AutoMigrate
│   │   │   ├── models.go                    # GORM table structs (`gorm.Model`, JSONB/Text serialized value objects)
│   │   │   ├── mappers.go                   # Explicit Domain <-> GORM model mappers
│   │   │   └── repositories.go              # GORM repository implementations (Audit, Rule, Query, QueryAudit, PHI, Guideline)
│   │   └── seed/
│   │       └── fy2027_seed.go               # Versioned FY2027 CDI rules, Guideline refs, and Sample Audit Cases
│   └── adapter/http/                        # Net/HTTP JSON API (stdlib ServeMux Go 1.22+ routing)
│       ├── router.go                        # REST routes, CORS, RBAC Auth, PHI Access & request logging middleware
│       ├── auth_middleware.go               # HS256 JWT + RBAC & dev-token / optional dev-header auth
│       └── handlers.go                      # /api/v1/* HTTP handlers (audits, coding, queries, rules, guidelines, audit-logs)
├── go.mod
└── go.sum
```

### 2.2 Frontend: Angular Clean Architecture + Strict External Templates/Styles (`frontend/`)
**Hard Constraints Enforced Everywhere:**
- **No inline HTML:** Every `@Component` uses `templateUrl: './<name>.component.html'`. Zero `template: '...'`.
- **No inline CSS:** Every `@Component` uses `styleUrl: './<name>.component.scss'`. Zero `styles: [...]` and zero inline `style="..."` bindings in HTML templates.
- **Clean Architecture Layers inside `frontend/src/app/`:**
  - `core/domain/`: Pure TypeScript interfaces, union types, and domain helpers (zero Angular/RxJS/HTTP imports).
  - `core/application/ports/`: Abstract injection tokens / repository contracts (`AuditGateway`, `QueryGateway`, `RuleGateway`, `GuidelineGateway`).
  - `core/application/usecases/`: Signal-based reactive application facades (`AuditWorkbenchFacade`, `QueryQueueFacade`, `RuleCatalogFacade`).
  - `infrastructure/http/`: Concrete `HttpClient` gateway adapters mapping REST JSON payloads to domain models.
  - `presentation/`:
    - `layout/`: Shell navigation, clinical status bar, FY 2027 active-ruleset badge.
    - `features/dashboard/`: Pipeline overview, KPI cards (Active Audits, Pending CDI Review, Blocked by Firewall, Approved Queries), recent evaluations.
    - `features/audit-workbench/`: Full 14-section CDI Documentation Audit Form matching `CDI_Documentation_Audit_Form_12_2_2026.docx`, side-by-side live Rule Evaluation Pipeline output, evidence provenance, and one-click compliant query drafting.
    - `features/query-compliance/`: CDI Specialist Review Queue, Compliance Firewall violation breakdown (leading language, missing `Other`/`Unable to determine`, reimbursement language, unsupported option, duplicate suppression), Approve / Request Revision / Physician Response recording.
    - `features/rules-catalog/`: Inspect & filter versioned FY 2027 Universal + Disease-Specific CDI rules (`Rule_ID`, `Trigger`, `Required_Indicators`, `Contradictory_Indicators`, `Exclusion_Criteria`, `Guideline_Source`, `Effective_Date`).
    - `features/guidelines-browser/`: Searchable FY 2027 ICD-10-CM Official Guidelines reference mapped directly to Sections I, II, III, IV, and Appendix I (POA).

---

## 3. Implementation Roadmap

| Phase | Scope | Key Deliverables |
|---|---|---|
| **Phase 1: Domain & Rules Engine Core** | Pure Go domain entities, 11-stage CDI evaluation pipeline, AHIMA/ACDIS compliance firewall, FY 2027 seeded rules | `internal/domain/*`, `internal/usecase/*`, `internal/infrastructure/seed/fy2027_seed.go`, unit tests (`engine_test.go`, `compliance_firewall_test.go`) |
| **Phase 2: GORM Persistence & REST API** | GORM models + domain mappers, SQLite/Postgres auto-migration, REST handlers for audits, evaluations, queries, rules, guidelines | `internal/infrastructure/persistence/gorm/*`, `internal/adapter/http/*`, `cmd/api/main.go` |
| **Phase 3: Angular Clean Architecture UI** | Standalone Angular app (strict external `.html` + `.scss`), domain/application/infrastructure layers, 14-section Audit Form, Query Compliance Workbench, Rules & FY 2027 Guidelines views | `frontend/src/app/core/*`, `frontend/src/app/infrastructure/*`, `frontend/src/app/presentation/*` |
| **Phase 4: End-to-End Integration & Verification** | Run `go test ./...`, build backend binary, `npm install` + `ng build` + `ng test`, verify sample clinical scenarios (HF specificity, Urosepsis, ARF hypoxemia, CKD/ESRD, Leading Query Firewall block) | Verified build, passing backend & frontend test suites |
