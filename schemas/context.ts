export type ContextConfidence =
  | "high"
  | "medium"
  | "low";

export type ContextStatus =
  | "active"
  | "resolved"
  | "uncertain";

export interface EvidenceRef {
  eventId: string;
  description?: string;
}

export interface ContextItem {
  id: string;
  summary: string;
  confidence: ContextConfidence;
  evidence: EvidenceRef[];
  status: ContextStatus;
}

export interface DevelopmentContext {
  intent: ContextItem[];
  decisions: ContextItem[];
  discoveries: ContextItem[];
  constraints: ContextItem[];
  bugHistory: ContextItem[];
  relationships: ContextItem[];
  currentState: ContextItem[];
  unfinishedWork: ContextItem[];
  unresolvedQuestions: ContextItem[];
  nextSteps: ContextItem[];
}
