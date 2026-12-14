export type QueryType = 'open_ended' | 'multiple_choice' | 'yes_no';
export type QueryStatus =
  | 'pending_cdi_review'
  | 'compliance_blocked'
  | 'approved'
  | 'sent_to_provider'
  | 'answered'
  | 'suppressed'
  | 'cancelled';

export type FirewallDecision = 'PASS' | 'BLOCK' | 'MANUAL_REVIEW';

export interface QueryOption {
  label: string;
  evidenceCitation?: string;
  isEscapeOption: boolean;
}

export interface ComplianceViolation {
  code: string;
  severity: 'block' | 'warning';
  ruleReference: string;
  message: string;
  matchedFragment?: string;
}

export interface ComplianceCheckResult {
  passed: boolean;
  firewallDecision: FirewallDecision;
  violations: ComplianceViolation[];
  checkedAt: string;
}

export interface PhysicianQuery {
  id: string;
  auditId: string;
  ruleId: string;
  ruleVersion: string;
  clinicalFamily?: string;
  guidelineSource: string;
  documentationIssue: string;
  clinicalEvidenceAndSource: string;
  nonleadingQueryText: string;
  queryType: QueryType;
  options: QueryOption[];
  status: QueryStatus;
  complianceResult: ComplianceCheckResult;
  cdiReviewer?: string;
  cdiReviewNotes?: string;
  providerResponse?: string;
  providerResponseAt?: string;
  createdAt?: string;
  updatedAt?: string;
}

export type RuleLayer = 'universal' | 'disease_specific' | 'query_generation' | 'compliance';
export type RuleOutcome = 'NO_QUERY' | 'QUERY_CANDIDATE' | 'CDI_MANUAL_REVIEW' | 'SUPPRESSED';
export type Priority = 'critical' | 'high' | 'medium' | 'low';

export interface CDIRule {
  id: string;
  ruleId: string;
  ruleName: string;
  ruleLayer: RuleLayer;
  clinicalCategory: string;
  triggerKeywords: string[];
  triggerInEvidenceOnly: boolean;
  requiredIndicators: string[];
  supportingIndicators: string[];
  contradictoryIndicators: string[];
  documentationRequired: string[];
  exclusionCriteria: string[];
  queryThreshold: number;
  gapType: string;
  queryType: QueryType;
  allowedResponses: string[];
  prohibitedResponses: string[];
  queryTemplate: string;
  humanReviewRequired: boolean;
  priority: Priority;
  ruleVersion: string;
  clinicalFamily?: string;
  guidelineSource: string;
  effectiveDate: string;
  active: boolean;
}

export interface EvidenceMatch {
  indicator: string;
  source: string;
  excerpt: string;
}

export interface RuleEvaluationResult {
  ruleId: string;
  ruleName: string;
  ruleVersion: string;
  clinicalFamily?: string;
  guidelineSource: string;
  clinicalCategory: string;
  gapType: string;
  priority: Priority;
  outcome: RuleOutcome;
  documentationGap: string;
  supportingMatches: EvidenceMatch[];
  contradictoryMatches: EvidenceMatch[];
  documentationPresent: string[];
  exclusionsTriggered: string[];
  confidenceScore: number;
  confidenceLabel?: string;
  documentationState?: string;
  queryDecisionType?: string;
  auditTrace?: string[];
  reasonsFired: string[];
  proposedQueryDraft?: PhysicianQuery;
}

export interface TimelineEvent {
  stage: string;
  source: string;
  summary: string;
}

export interface ClinicalMetrics {
  hasLvef: boolean;
  lvefPercent?: number;
  hfPhenotypeHint?: string;
  hasCreatinine: boolean;
  creatinineCurrent?: number;
  creatinineBaseline?: number;
  creatinineDelta?: number;
  isAkiByKdigo: boolean;
  hasLactate: boolean;
  lactate?: number;
  hasBnp: boolean;
  bnp?: number;
  hasAbg: boolean;
  abgPh?: number;
  paco2?: number;
  pao2?: number;
  hasBmi: boolean;
  bmi?: number;
  weightLossPct?: number;
}

export interface PipelineRunResult {
  engineVersion?: string;
  guidelineVersion?: string;
  auditId: string;
  clinicalDataExtractedCount: number;
  providerDocsExtractedCount: number;
  clinicalMetrics?: ClinicalMetrics;
  timeline: TimelineEvent[];
  diagnosisComparisonNotes: string[];
  evaluations: RuleEvaluationResult[];
  queryCandidatesCount: number;
  manualReviewCount: number;
  complianceBlockedCount: number;
  generatedQueries: PhysicianQuery[];
  executedAt: string;
}

export interface GuidelineReference {
  id: string;
  sectionCode: string;
  title: string;
  fiscalYear: string;
  effectivePeriod: string;
  pageRange: string;
  summary: string;
  keyRules: string[];
  cdiTriggers: string[];
}

export interface QueryAuditEvent {
  id: string;
  queryId: string;
  auditId: string;
  eventType: string;
  actor: string;
  actorRole: string;
  previousStatus?: QueryStatus;
  newStatus: QueryStatus;
  notes?: string;
  queryTextSnapshot: string;
  firewallDecision: FirewallDecision;
  violationCount: number;
  createdAt: string;
}

export interface CodingValidationIssue {
  code: string;
  severity: 'error' | 'warning' | 'info';
  guidelineSection: string;
  message: string;
  affectedCodes?: string[];
}

export interface CodingValidationReport {
  auditId: string;
  valid: boolean;
  issues: CodingValidationIssue[];
  suggestedLinkages: string[];
  checkedAt: string;
}

export interface PHIAccessLog {
  id: string;
  method: string;
  path: string;
  actor: string;
  actorRole: string;
  resourceType: string;
  resourceId?: string;
  statusCode: number;
  accessedAt: string;
}

export interface ExtractedFieldSpan {
  section: string;
  field: string;
  value: string;
  quoteSpan: string;
  confidence: number;
}

export interface StructuredExtractionOutput {
  providerMode: string;
  phiRedacted: boolean;
  redactedEntityCount: number;
  rawOcrText?: string;
  chiefComplaint?: string;
  edNotes?: string;
  edDiagnoses?: string;
  hpi?: string;
  pastMedicalHistory?: string;
  physicalExam?: string;
  assessmentAndPlan?: string;
  principalDiagnosis?: string;
  secondaryDiagnoses?: string;
  dischargeDiagnoses?: string;
  labsSummary?: string;
  lactate?: string;
  troponinOrBnp?: string;
  cultures?: string;
  abgOrVbg?: string;
  medications?: string;
  antibiotics?: string;
  radiologySummary?: string;
  echocardiogramEf?: string;
  respiratorySupport?: string;
  nutritionAssessment?: string;
  extractedSpans: ExtractedFieldSpan[];
  updatedAudit?: import('./audit.model').CDIAudit;
}

export interface ReportGapItem {
  ruleId: string;
  ruleName: string;
  outcome: RuleOutcome;
  guidelineSource: string;
  documentationGap: string;
  evidenceCount: number;
}

export interface ReportQueryItem {
  queryId: string;
  ruleId: string;
  status: QueryStatus;
  firewallDecision: FirewallDecision;
  issue: string;
  providerResponse?: string;
}

export interface ClinicalIndicatorsSummary {
  historyAndPhysical: string;
  physicianProgressNotes: string;
  laboratoryFindings: string;
  vitalSigns: string;
  diagnosticStudies: string;
  physicalExamination: string;
  treatmentAndInterventions: string;
  additionalClinicalFindings: string;
}

export interface CDIAuditReport {
  reportId: string;
  auditId: string;
  encounterId: string;
  patientMrn: string;
  providerMode: string;
  guidelineCycle: string;
  executiveSummary: string;
  clinicalTimelineNarrative: string;
  clinicalMetrics: ClinicalMetrics;
  identifiedGaps: ReportGapItem[];
  queryGovernanceSummary: ReportQueryItem[];
  codingValidation: CodingValidationReport;
  recommendationsNarrative: string;
  clinicalIndicators?: ClinicalIndicatorsSummary;
  documentationClarifications?: string[];
  physicianQueryStatements?: string[];
  markdownReport: string;
  generatedAt: string;
}
