export type AuditStatus = 'draft' | 'in_review' | 'query_pending' | 'completed';
export type POAIndicator = 'Y' | 'N' | 'U' | 'W' | 'E';

export interface PatientDemographics {
  patientMrn: string;
  encounterId: string;
  dateOfBirth: string;
  gender: string;
  admissionDate: string;
  admissionTime: string;
  dischargeDate: string;
  dischargeTime: string;
  patientStatus: string;
}

export interface AuditInformation {
  reviewDate: string;
  auditor: string;
  status: AuditStatus;
  auditorNotes?: string;
}

export interface EmergencyDepartmentSection {
  chiefComplaint: string;
  edNotes: string;
  edDiagnoses: string;
}

export interface HistoryAndPhysicalSection {
  historyAndPhysical: string;
  historyOfPresentIllness: string;
  pastMedicalSurgicalHistory: string;
  familyAndSocialHistory: string;
  physicalExamination: string;
  assessmentAndPlan: string;
}

export interface DiagnosisEntry {
  code: string;
  description: string;
  poa: POAIndicator;
  role: string;
}

export interface DiagnosesSection {
  admittingDiagnosis: string;
  principalDiagnosis: string;
  secondaryDiagnoses: string;
  differentialDiagnoses: string;
  dischargeDiagnoses: string;
  uncertainOrConflictingDiagnoses: string;
}

export interface LaboratoryResultsSection {
  cbc: string;
  cmpOrBmp: string;
  abgOrVbg: string;
  lactate: string;
  troponinOrBnp: string;
  culturesAndMicrobiology: string;
  coagulation: string;
  otherLabsAndTrends: string;
}

export interface PhysicianDocumentationSection {
  dailyProgressNotes: string;
  consultationsAndSpecialistNotes: string;
  dischargeSummary: string;
  conflictingDocumentation: string;
}

export interface MedicationsAndTreatmentsSection {
  homeMedications: string;
  inpatientMedicationsAndIndications: string;
  antibiotics: string;
  ivFluidsAndVasopressors: string;
  otherTreatmentsAndResponse: string;
  ivFluids: string;
  otherMedications: string;
}

export interface SurgeryAndProceduresSection {
  operativeReport: string;
  procedureNotes: string;
  complications: string;
  implantsAndDevices: string;
}

export interface RadiologyAndImagingSection {
  xray: string;
  ctScan: string;
  mri: string;
  ultrasound: string;
  petNuclearMedicine: string;
  otherImaging: string;
}

export interface CardiacRespiratoryDiagnosticsSection {
  ekg: string;
  echocardiogramEf: string;
  stressTest: string;
  cardiacCatheterization: string;
  oxygenRequirementsAndBaseline: string;
  mechanicalVentilationBipapCpap: string;
}

export interface InterdisciplinarySection {
  nutritionMalnutritionAssessment: string;
  woundCarePressureInjuryStaging: string;
  ptOtSpeechTherapy: string;
}

export interface ClinicalValidationSection {
  contradictoryFindings: string;
  treatment: string;
}

export interface CodingAndDRGAuditSection {
  proposedPrincipalIcd10Cm: string;
  workingMsDrg: string;
  finalMsDrg: string;
  soiRom: string;
  secondaryIcd10CodesAndPoa: DiagnosisEntry[];
  icd10PcsProcedures: string;
  ccMccReview: string;
  sequencingAndCodingRationale: string;
  documentationDeficiencies: string;
  recommendations: string;
}

export interface CDIAudit {
  id: string;
  demographics: PatientDemographics;
  auditInfo: AuditInformation;
  emergencyDepartment: EmergencyDepartmentSection;
  historyAndPhysical: HistoryAndPhysicalSection;
  diagnoses: DiagnosesSection;
  laboratoryResults: LaboratoryResultsSection;
  physicianDocumentation: PhysicianDocumentationSection;
  medicationsAndTreatments: MedicationsAndTreatmentsSection;
  surgeryAndProcedures: SurgeryAndProceduresSection;
  radiologyAndImaging: RadiologyAndImagingSection;
  cardiacAndRespiratoryDiagnostics: CardiacRespiratoryDiagnosticsSection;
  interdisciplinaryDocumentation: InterdisciplinarySection;
  clinicalValidation: ClinicalValidationSection;
  codingAndDrgAudit: CodingAndDRGAuditSection;
  createdAt?: string;
  updatedAt?: string;
}

export function createEmptyAudit(): CDIAudit {
  const today = new Date().toISOString().slice(0, 10);
  return {
    id: '',
    demographics: {
      patientMrn: '',
      encounterId: '',
      dateOfBirth: '',
      gender: '',
      admissionDate: '',
      admissionTime: '',
      dischargeDate: '',
      dischargeTime: '',
      patientStatus: 'Inpatient'
    },
    auditInfo: {
      reviewDate: today,
      auditor: 'CDI Specialist',
      status: 'draft',
      auditorNotes: ''
    },
    emergencyDepartment: {
      chiefComplaint: '',
      edNotes: '',
      edDiagnoses: ''
    },
    historyAndPhysical: {
      historyAndPhysical: '',
      historyOfPresentIllness: '',
      pastMedicalSurgicalHistory: '',
      familyAndSocialHistory: '',
      physicalExamination: '',
      assessmentAndPlan: ''
    },
    diagnoses: {
      admittingDiagnosis: '',
      principalDiagnosis: '',
      secondaryDiagnoses: '',
      differentialDiagnoses: '',
      dischargeDiagnoses: '',
      uncertainOrConflictingDiagnoses: ''
    },
    laboratoryResults: {
      cbc: '',
      cmpOrBmp: '',
      abgOrVbg: '',
      lactate: '',
      troponinOrBnp: '',
      culturesAndMicrobiology: '',
      coagulation: '',
      otherLabsAndTrends: ''
    },
    physicianDocumentation: {
      dailyProgressNotes: '',
      consultationsAndSpecialistNotes: '',
      dischargeSummary: '',
      conflictingDocumentation: ''
    },
    medicationsAndTreatments: {
      homeMedications: '',
      inpatientMedicationsAndIndications: '',
      antibiotics: '',
      ivFluidsAndVasopressors: '',
      otherTreatmentsAndResponse: '',
      ivFluids: '',
      otherMedications: ''
    },
    surgeryAndProcedures: {
      operativeReport: '',
      procedureNotes: '',
      complications: '',
      implantsAndDevices: ''
    },
    radiologyAndImaging: {
      xray: '',
      ctScan: '',
      mri: '',
      ultrasound: '',
      petNuclearMedicine: '',
      otherImaging: ''
    },
    cardiacAndRespiratoryDiagnostics: {
      ekg: '',
      echocardiogramEf: '',
      stressTest: '',
      cardiacCatheterization: '',
      oxygenRequirementsAndBaseline: '',
      mechanicalVentilationBipapCpap: ''
    },
    interdisciplinaryDocumentation: {
      nutritionMalnutritionAssessment: '',
      woundCarePressureInjuryStaging: '',
      ptOtSpeechTherapy: ''
    },
    clinicalValidation: {
      contradictoryFindings: '',
      treatment: ''
    },
    codingAndDrgAudit: {
      proposedPrincipalIcd10Cm: '',
      workingMsDrg: '',
      finalMsDrg: '',
      soiRom: '',
      secondaryIcd10CodesAndPoa: [],
      icd10PcsProcedures: '',
      ccMccReview: '',
      sequencingAndCodingRationale: '',
      documentationDeficiencies: '',
      recommendations: ''
    }
  };
}
