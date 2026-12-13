import { CommonModule } from '@angular/common';
import { Component, HostListener, NgZone, OnDestroy, OnInit, effect, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
import { CdiWorkbenchFacade } from '../../../core/application/facades/cdi-workbench.facade';
import { OcrImagePayload } from '../../../core/application/ports/gateways';
import { CDIAudit, DiagnosisEntry, createEmptyAudit } from '../../../core/domain/audit.model';
import { StructuredExtractionOutput } from '../../../core/domain/cdi-engine.model';
import { VoiceInputDirective } from '../../shared/voice-input.directive';

type SectionTab =
  | 'demographics'
  | 'ed_hp'
  | 'diagnoses'
  | 'labs'
  | 'physician_meds'
  | 'procedures_imaging'
  | 'cardiac_interdisciplinary'
  | 'coding_drg';

@Component({
  selector: 'app-audit-workbench',
  standalone: true,
  imports: [CommonModule, FormsModule, VoiceInputDirective],
  templateUrl: './audit-workbench.component.html',
  styleUrl: './audit-workbench.component.scss'
})
export class AuditWorkbenchComponent implements OnInit, OnDestroy {
  readonly facade = inject(CdiWorkbenchFacade);
  private readonly router = inject(Router);
  private readonly zone = inject(NgZone);

  activeTab: SectionTab = 'demographics';
  draft: CDIAudit = createEmptyAudit();

  // OCR Image Upload & Clinical Extraction state
  ocrPanelOpen = false;
  ocrDragOver = false;
  ocrEnhanceContrast = true;
  ocrImages: OcrImagePayload[] = [];
  ocrRawText = '';

  // Full-Chart Voice Dictation state
  readonly speechSupported =
    typeof window !== 'undefined' &&
    ('SpeechRecognition' in window || 'webkitSpeechRecognition' in window);
  voiceModalOpen = false;
  voiceListening = false;
  voiceTranscript = '';
  voiceInterim = '';
  private fullVoiceRecognition: {
    continuous: boolean;
    interimResults: boolean;
    lang: string;
    onresult: ((ev: { resultIndex: number; results: ArrayLike<{ isFinal: boolean; 0: { transcript: string } }> }) => void) | null;
    onerror: (() => void) | null;
    onend: (() => void) | null;
    start(): void;
    stop(): void;
  } | null = null;

  readonly sectionTabs: { id: SectionTab; badge: string; label: string }[] = [
    { id: 'demographics', badge: '1–2', label: 'Demographics & Audit' },
    { id: 'ed_hp', badge: '3–4', label: 'ED & H&P' },
    { id: 'diagnoses', badge: '5', label: 'Diagnoses' },
    { id: 'labs', badge: '6', label: 'Lab Results' },
    { id: 'physician_meds', badge: '7–8', label: 'Notes & Meds' },
    { id: 'procedures_imaging', badge: '9–10', label: 'Surgery & Radiology' },
    { id: 'cardiac_interdisciplinary', badge: '11–13', label: 'Card/Resp & Validation' },
    { id: 'coding_drg', badge: '14', label: 'Coding & DRG Review' }
  ];

  constructor() {
    effect(() => {
      const selected = this.facade.selectedAudit();
      this.draft = structuredClone(selected);
    });
  }

  ngOnInit(): void {
    if (this.facade.audits().length === 0) {
      this.facade.loadInitialWorkspace();
    }
  }

  setTab(tab: SectionTab): void {
    this.activeTab = tab;
  }

  currentTabIndex(): number {
    return this.sectionTabs.findIndex((t) => t.id === this.activeTab);
  }

  prevTab(): void {
    const idx = this.currentTabIndex();
    if (idx > 0) {
      this.activeTab = this.sectionTabs[idx - 1].id;
    }
  }

  nextTab(): void {
    const idx = this.currentTabIndex();
    if (idx >= 0 && idx < this.sectionTabs.length - 1) {
      this.activeTab = this.sectionTabs[idx + 1].id;
    }
  }

  sectionFilledSummary(tab: SectionTab): string {
    const countNonEmpty = (vals: (string | undefined | null)[]): number =>
      vals.filter((v) => typeof v === 'string' && v.trim().length > 0).length;

    switch (tab) {
      case 'demographics': {
        const vals = [
          this.draft.demographics.encounterId,
          this.draft.demographics.patientMrn,
          this.draft.demographics.dateOfBirth,
          this.draft.demographics.gender,
          this.draft.demographics.admissionDate,
          this.draft.demographics.patientStatus,
          this.draft.auditInfo.auditor,
          this.draft.auditInfo.status
        ];
        return `${countNonEmpty(vals)}/${vals.length}`;
      }
      case 'ed_hp': {
        const vals = [
          this.draft.emergencyDepartment.chiefComplaint,
          this.draft.emergencyDepartment.edNotes,
          this.draft.emergencyDepartment.edDiagnoses,
          this.draft.historyAndPhysical.historyAndPhysical,
          this.draft.historyAndPhysical.historyOfPresentIllness,
          this.draft.historyAndPhysical.pastMedicalSurgicalHistory,
          this.draft.historyAndPhysical.familyAndSocialHistory,
          this.draft.historyAndPhysical.physicalExamination,
          this.draft.historyAndPhysical.assessmentAndPlan
        ];
        return `${countNonEmpty(vals)}/${vals.length}`;
      }
      case 'diagnoses': {
        const vals = [
          this.draft.diagnoses.admittingDiagnosis,
          this.draft.diagnoses.principalDiagnosis,
          this.draft.diagnoses.secondaryDiagnoses,
          this.draft.diagnoses.differentialDiagnoses,
          this.draft.diagnoses.dischargeDiagnoses,
          this.draft.diagnoses.uncertainOrConflictingDiagnoses
        ];
        return `${countNonEmpty(vals)}/${vals.length}`;
      }
      case 'labs': {
        const vals = [
          this.draft.laboratoryResults.cbc,
          this.draft.laboratoryResults.cmpOrBmp,
          this.draft.laboratoryResults.abgOrVbg,
          this.draft.laboratoryResults.lactate,
          this.draft.laboratoryResults.troponinOrBnp,
          this.draft.laboratoryResults.culturesAndMicrobiology,
          this.draft.laboratoryResults.coagulation,
          this.draft.laboratoryResults.otherLabsAndTrends
        ];
        return `${countNonEmpty(vals)}/${vals.length}`;
      }
      case 'physician_meds': {
        const vals = [
          this.draft.physicianDocumentation.dailyProgressNotes,
          this.draft.physicianDocumentation.consultationsAndSpecialistNotes,
          this.draft.physicianDocumentation.dischargeSummary,
          this.draft.physicianDocumentation.conflictingDocumentation,
          this.draft.medicationsAndTreatments.homeMedications,
          this.draft.medicationsAndTreatments.inpatientMedicationsAndIndications,
          this.draft.medicationsAndTreatments.antibiotics,
          this.draft.medicationsAndTreatments.ivFluidsAndVasopressors,
          this.draft.medicationsAndTreatments.otherTreatmentsAndResponse
        ];
        return `${countNonEmpty(vals)}/${vals.length}`;
      }
      case 'procedures_imaging': {
        const vals = [
          this.draft.surgeryAndProcedures.operativeReport,
          this.draft.surgeryAndProcedures.procedureNotes,
          this.draft.surgeryAndProcedures.complications,
          this.draft.surgeryAndProcedures.implantsAndDevices,
          this.draft.radiologyAndImaging.xray,
          this.draft.radiologyAndImaging.ctScan,
          this.draft.radiologyAndImaging.mri,
          this.draft.radiologyAndImaging.ultrasound,
          this.draft.radiologyAndImaging.petNuclearMedicine,
          this.draft.radiologyAndImaging.otherImaging
        ];
        return `${countNonEmpty(vals)}/${vals.length}`;
      }
      case 'cardiac_interdisciplinary': {
        const vals = [
          this.draft.cardiacAndRespiratoryDiagnostics.ekg,
          this.draft.cardiacAndRespiratoryDiagnostics.echocardiogramEf,
          this.draft.cardiacAndRespiratoryDiagnostics.stressTest,
          this.draft.cardiacAndRespiratoryDiagnostics.cardiacCatheterization,
          this.draft.cardiacAndRespiratoryDiagnostics.oxygenRequirementsAndBaseline,
          this.draft.cardiacAndRespiratoryDiagnostics.mechanicalVentilationBipapCpap,
          this.draft.interdisciplinaryDocumentation.nutritionMalnutritionAssessment,
          this.draft.interdisciplinaryDocumentation.woundCarePressureInjuryStaging,
          this.draft.interdisciplinaryDocumentation.ptOtSpeechTherapy,
          this.draft.clinicalValidation.contradictoryFindings,
          this.draft.clinicalValidation.treatment
        ];
        return `${countNonEmpty(vals)}/${vals.length}`;
      }
      case 'coding_drg': {
        const vals = [
          this.draft.codingAndDrgAudit.proposedPrincipalIcd10Cm,
          this.draft.codingAndDrgAudit.workingMsDrg,
          this.draft.codingAndDrgAudit.finalMsDrg,
          this.draft.codingAndDrgAudit.soiRom,
          this.draft.codingAndDrgAudit.icd10PcsProcedures,
          this.draft.codingAndDrgAudit.ccMccReview,
          this.draft.codingAndDrgAudit.sequencingAndCodingRationale,
          this.draft.codingAndDrgAudit.documentationDeficiencies,
          this.draft.codingAndDrgAudit.recommendations
        ];
        return `${countNonEmpty(vals)}/${vals.length}`;
      }
    }
  }

  onSelectAuditId(id: string): void {
    const found = this.facade.audits().find((a) => a.id === id);
    if (found) {
      this.facade.selectAudit(found);
    }
  }

  newAudit(): void {
    this.facade.startNewAudit();
  }

  saveOnly(): void {
    this.facade.saveAudit(this.draft, false);
  }

  saveAndEvaluate(): void {
    this.facade.saveAudit(this.draft, true);
    this.facade.validateCurrentCoding(this.draft);
  }

  validateCoding(): void {
    this.facade.validateCurrentCoding(this.draft);
  }

  openQueryReview(): void {
    this.facade.refreshQueries(this.draft.id || undefined);
    this.router.navigate(['/queries']);
  }

  generateReport(): void {
    if (this.draft.id) {
      this.facade.generateAuditReport(this.draft.id);
    }
  }

  downloadReport(format: 'pdf' | 'docx'): void {
    this.facade.downloadAuditReport(this.draft.id, this.draft.demographics.encounterId, format);
  }

  onFhirFileSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) {
      return;
    }
    const reader = new FileReader();
    reader.onload = () => {
      try {
        const parsed = JSON.parse(String(reader.result ?? '{}'));
        this.facade.importFhirBundle(parsed);
      } catch {
        this.facade.errorMessage.set('Invalid FHIR R4 JSON bundle file.');
      }
    };
    reader.readAsText(file);
    input.value = '';
  }

  toggleOcrPanel(): void {
    this.ocrPanelOpen = !this.ocrPanelOpen;
  }

  toggleVoiceModal(): void {
    this.voiceModalOpen = !this.voiceModalOpen;
    if (!this.voiceModalOpen) {
      this.stopFullVoiceDictation();
    }
  }

  toggleFullVoiceDictation(): void {
    if (this.voiceListening) {
      this.stopFullVoiceDictation();
      return;
    }

    type RecCtor = new () => NonNullable<AuditWorkbenchComponent['fullVoiceRecognition']>;
    const win = window as unknown as {
      SpeechRecognition?: RecCtor;
      webkitSpeechRecognition?: RecCtor;
    };
    const Ctor = win.SpeechRecognition ?? win.webkitSpeechRecognition;
    if (!Ctor) {
      this.facade.errorMessage.set('Speech-to-text is not supported in this browser. Please use Chrome or Edge.');
      return;
    }

    const rec = new Ctor();
    rec.continuous = true;
    rec.interimResults = true;
    rec.lang = 'en-US';

    rec.onresult = (event) => {
      this.zone.run(() => {
        let interim = '';
        let finalized = '';
        for (let i = event.resultIndex; i < event.results.length; i++) {
          const chunk = event.results[i][0]?.transcript ?? '';
          if (event.results[i].isFinal) {
            finalized += chunk + ' ';
          } else {
            interim += chunk;
          }
        }
        if (finalized.trim()) {
          const cur = this.voiceTranscript.trim();
          this.voiceTranscript = cur ? `${cur} ${finalized.trim()}` : finalized.trim();
        }
        this.voiceInterim = interim.trim();
      });
    };

    rec.onerror = () => {
      this.zone.run(() => this.stopFullVoiceDictation());
    };

    rec.onend = () => {
      this.zone.run(() => {
        this.voiceListening = false;
        this.voiceInterim = '';
      });
    };

    this.fullVoiceRecognition = rec;
    this.voiceListening = true;
    rec.start();
  }

  stopFullVoiceDictation(): void {
    if (this.fullVoiceRecognition) {
      try {
        this.fullVoiceRecognition.stop();
      } catch {
        // Ignore already-stopped recognition
      }
      this.fullVoiceRecognition = null;
    }
    this.voiceListening = false;
    this.voiceInterim = '';
  }

  clearVoiceTranscript(): void {
    this.voiceTranscript = '';
    this.voiceInterim = '';
  }

  populateFromVoice(runCdiAfter: boolean): void {
    const text = this.voiceTranscript.trim();
    if (!text) {
      return;
    }
    this.stopFullVoiceDictation();
    this.facade.analyzeRawClinicalNote(this.draft.id, text, true, (res) => {
      this.applyExtractionToDraft(res);
      this.voiceModalOpen = false;
      if (runCdiAfter) {
        this.saveAndEvaluate();
      }
    });
  }

  @HostListener('window:beforeunload', ['$event'])
  onBeforeUnload(event: BeforeUnloadEvent): void {
    if (this.hasUnsavedChanges()) {
      event.preventDefault();
    }
  }

  hasUnsavedChanges(): boolean {
    try {
      return JSON.stringify(this.draft) !== JSON.stringify(this.facade.selectedAudit());
    } catch {
      return false;
    }
  }

  ngOnDestroy(): void {
    this.stopFullVoiceDictation();
  }

  onOcrFileSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files.length > 0) {
      Array.from(input.files).forEach((file) => {
        if (file.type.startsWith('image/') || file.type === 'application/pdf' || file.name.toLowerCase().endsWith('.pdf')) {
          this.loadOcrFile(file);
        }
      });
    }
    input.value = '';
  }

  onOcrDragOver(event: DragEvent): void {
    event.preventDefault();
    this.ocrDragOver = true;
  }

  onOcrDragLeave(event: DragEvent): void {
    event.preventDefault();
    this.ocrDragOver = false;
  }

  onOcrDrop(event: DragEvent): void {
    event.preventDefault();
    this.ocrDragOver = false;
    const files = event.dataTransfer?.files;
    if (files && files.length > 0) {
      Array.from(files).forEach((file) => {
        if (file.type.startsWith('image/') || file.type === 'application/pdf' || file.name.toLowerCase().endsWith('.pdf')) {
          this.loadOcrFile(file);
        }
      });
    }
  }

  private loadOcrFile(file: File): void {
    this.ocrPanelOpen = true;
    const isPdf = file.type === 'application/pdf' || file.name.toLowerCase().endsWith('.pdf');
    const mimeType = isPdf ? 'application/pdf' : file.type || 'image/png';
    const reader = new FileReader();
    reader.onload = () => {
      const dataUrl = typeof reader.result === 'string' ? reader.result : '';
      if (!dataUrl) {
        return;
      }
      if (isPdf) {
        this.ocrImages = [
          ...this.ocrImages,
          { fileName: file.name, mimeType, imageBase64: dataUrl }
        ];
        return;
      }
      this.preprocessOcrImage(dataUrl, mimeType, (processedUrl, outMime) => {
        this.ocrImages = [
          ...this.ocrImages,
          { fileName: file.name, mimeType: outMime, imageBase64: processedUrl }
        ];
      });
    };
    reader.readAsDataURL(file);
  }

  private preprocessOcrImage(
    dataUrl: string,
    mimeType: string,
    done: (processedDataUrl: string, outMime: string) => void
  ): void {
    if (typeof Image === 'undefined' || typeof document === 'undefined') {
      done(dataUrl, mimeType);
      return;
    }
    const img = new Image();
    img.onload = () => {
      const maxDim = 2048;
      let { width, height } = img;
      if (width > maxDim || height > maxDim) {
        const scale = Math.min(maxDim / width, maxDim / height);
        width = Math.round(width * scale);
        height = Math.round(height * scale);
      }
      const canvas = document.createElement('canvas');
      canvas.width = width;
      canvas.height = height;
      const ctx = canvas.getContext('2d');
      if (!ctx) {
        done(dataUrl, mimeType);
        return;
      }
      if (this.ocrEnhanceContrast) {
        ctx.filter = 'grayscale(100%) contrast(135%) brightness(105%)';
      }
      ctx.drawImage(img, 0, 0, width, height);
      const outMime = mimeType === 'image/png' ? 'image/png' : 'image/jpeg';
      done(canvas.toDataURL(outMime, 0.92), outMime);
    };
    img.onerror = () => done(dataUrl, mimeType);
    img.src = dataUrl;
  }

  moveOcrImage(index: number, delta: -1 | 1): void {
    const target = index + delta;
    if (target < 0 || target >= this.ocrImages.length) {
      return;
    }
    const copy = [...this.ocrImages];
    [copy[index], copy[target]] = [copy[target], copy[index]];
    this.ocrImages = copy;
  }

  removeOcrImage(index: number): void {
    this.ocrImages = this.ocrImages.filter((_, idx) => idx !== index);
  }

  clearOcrImage(): void {
    this.ocrImages = [];
  }

  runOcrScanAndPopulate(): void {
    if (this.ocrImages.length === 0) {
      return;
    }
    this.facade.ocrScanClinicalImages(
      this.draft.id,
      this.ocrImages,
      true,
      (res) => this.applyExtractionToDraft(res)
    );
  }

  extractFromOcrText(): void {
    if (!this.ocrRawText.trim()) {
      return;
    }
    this.facade.analyzeRawClinicalNote(
      this.draft.id,
      this.ocrRawText,
      true,
      (res) => this.applyExtractionToDraft(res)
    );
  }

  private applyExtractionToDraft(res: StructuredExtractionOutput): void {
    if (res.rawOcrText) {
      this.ocrRawText = res.rawOcrText;
    }
    if (res.updatedAudit) {
      this.draft = structuredClone(res.updatedAudit);
      return;
    }
    const appendField = (existing: string, incoming?: string): string => {
      const val = (incoming ?? '').trim();
      if (!val) {
        return existing;
      }
      const cur = (existing ?? '').trim();
      if (!cur) {
        return val;
      }
      return cur.includes(val) ? cur : `${cur}\n${val}`;
    };

    this.draft.emergencyDepartment.chiefComplaint = appendField(this.draft.emergencyDepartment.chiefComplaint, res.chiefComplaint);
    this.draft.emergencyDepartment.edNotes = appendField(this.draft.emergencyDepartment.edNotes, res.edNotes);
    this.draft.emergencyDepartment.edDiagnoses = appendField(this.draft.emergencyDepartment.edDiagnoses, res.edDiagnoses);
    this.draft.historyAndPhysical.historyOfPresentIllness = appendField(this.draft.historyAndPhysical.historyOfPresentIllness, res.hpi);
    this.draft.historyAndPhysical.pastMedicalSurgicalHistory = appendField(this.draft.historyAndPhysical.pastMedicalSurgicalHistory, res.pastMedicalHistory);
    this.draft.historyAndPhysical.physicalExamination = appendField(this.draft.historyAndPhysical.physicalExamination, res.physicalExam);
    this.draft.historyAndPhysical.assessmentAndPlan = appendField(this.draft.historyAndPhysical.assessmentAndPlan, res.assessmentAndPlan);
    this.draft.diagnoses.principalDiagnosis = appendField(this.draft.diagnoses.principalDiagnosis, res.principalDiagnosis);
    this.draft.diagnoses.secondaryDiagnoses = appendField(this.draft.diagnoses.secondaryDiagnoses, res.secondaryDiagnoses);
    this.draft.diagnoses.dischargeDiagnoses = appendField(this.draft.diagnoses.dischargeDiagnoses, res.dischargeDiagnoses);
    this.draft.laboratoryResults.otherLabsAndTrends = appendField(this.draft.laboratoryResults.otherLabsAndTrends, res.labsSummary);
    this.draft.laboratoryResults.lactate = appendField(this.draft.laboratoryResults.lactate, res.lactate);
    this.draft.laboratoryResults.troponinOrBnp = appendField(this.draft.laboratoryResults.troponinOrBnp, res.troponinOrBnp);
    this.draft.laboratoryResults.culturesAndMicrobiology = appendField(this.draft.laboratoryResults.culturesAndMicrobiology, res.cultures);
    this.draft.laboratoryResults.abgOrVbg = appendField(this.draft.laboratoryResults.abgOrVbg, res.abgOrVbg);
    this.draft.medicationsAndTreatments.inpatientMedicationsAndIndications = appendField(this.draft.medicationsAndTreatments.inpatientMedicationsAndIndications, res.medications);
    this.draft.medicationsAndTreatments.antibiotics = appendField(this.draft.medicationsAndTreatments.antibiotics, res.antibiotics);
    this.draft.radiologyAndImaging.otherImaging = appendField(this.draft.radiologyAndImaging.otherImaging, res.radiologySummary);
    this.draft.cardiacAndRespiratoryDiagnostics.echocardiogramEf = appendField(this.draft.cardiacAndRespiratoryDiagnostics.echocardiogramEf, res.echocardiogramEf);
    this.draft.cardiacAndRespiratoryDiagnostics.oxygenRequirementsAndBaseline = appendField(this.draft.cardiacAndRespiratoryDiagnostics.oxygenRequirementsAndBaseline, res.respiratorySupport);
    this.draft.interdisciplinaryDocumentation.nutritionMalnutritionAssessment = appendField(this.draft.interdisciplinaryDocumentation.nutritionMalnutritionAssessment, res.nutritionAssessment);
  }

  addSecondaryDiagnosisCode(): void {
    const entry: DiagnosisEntry = {
      code: '',
      description: '',
      poa: 'Y',
      role: 'secondary'
    };
    this.draft.codingAndDrgAudit.secondaryIcd10CodesAndPoa.push(entry);
  }

  removeSecondaryDiagnosisCode(index: number): void {
    this.draft.codingAndDrgAudit.secondaryIcd10CodesAndPoa.splice(index, 1);
  }

  outcomeBadgeClass(outcome: string): string {
    switch (outcome) {
      case 'QUERY_CANDIDATE':
        return 'badge badge-warn';
      case 'CDI_MANUAL_REVIEW':
        return 'badge badge-danger';
      case 'NO_QUERY':
        return 'badge badge-success';
      default:
        return 'badge badge-info';
    }
  }
}
