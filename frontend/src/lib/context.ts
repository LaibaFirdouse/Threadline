/**
 * Helpers for the ten-section DevelopmentContext model.
 * Section keys/titles are exact per docs/architecture.md §6.5.
 */

import type {
  ContextConfidence,
  ContextItem,
  ContextItemKind,
  ContextStatus,
  DevelopmentContext,
  EvidenceRef,
} from "@schemas/context";

export const SECTION_KEYS = [
  "intent",
  "decisions",
  "discoveries",
  "constraints",
  "bugHistory",
  "relationships",
  "currentState",
  "unfinishedWork",
  "unresolvedQuestions",
  "nextSteps",
] as const;

export type SectionKey = (typeof SECTION_KEYS)[number];

export const SECTION_TITLES: Record<SectionKey, string> = {
  intent: "Project Intent",
  decisions: "Important Decisions",
  discoveries: "Discoveries",
  constraints: "Constraints",
  bugHistory: "Bug History",
  relationships: "Important Relationships",
  currentState: "Current State",
  unfinishedWork: "Unfinished Work",
  unresolvedQuestions: "Unresolved Questions",
  nextSteps: "Next Steps",
};

export const SECTION_HINTS: Record<SectionKey, string> = {
  intent: "What the project is for and where it is headed",
  decisions: "Significant technical or product decisions",
  discoveries: "Notable findings while working",
  constraints: "Limits and requirements the work must respect",
  bugHistory: "Past bugs and how they were resolved",
  relationships: "How modules, services, and concepts connect",
  currentState: "What is true about the codebase right now",
  unfinishedWork: "Work that is still in flight",
  unresolvedQuestions: "Open questions without a decided answer",
  nextSteps: "What should happen next",
};

export function emptyContext(): DevelopmentContext {
  return {
    intent: [],
    decisions: [],
    discoveries: [],
    constraints: [],
    bugHistory: [],
    relationships: [],
    currentState: [],
    unfinishedWork: [],
    unresolvedQuestions: [],
    nextSteps: [],
  };
}

export function sectionItems(context: DevelopmentContext, key: SectionKey): ContextItem[] {
  return context[key];
}

export function updateSection(
  context: DevelopmentContext,
  key: SectionKey,
  items: ContextItem[]
): DevelopmentContext {
  return { ...context, [key]: items };
}

export function updateItem(
  context: DevelopmentContext,
  key: SectionKey,
  itemId: string,
  patch: Partial<ContextItem>
): DevelopmentContext {
  return updateSection(
    context,
    key,
    sectionItems(context, key).map((item) => (item.id === itemId ? { ...item, ...patch } : item))
  );
}

export function removeItem(context: DevelopmentContext, key: SectionKey, itemId: string): DevelopmentContext {
  return updateSection(
    context,
    key,
    sectionItems(context, key).filter((item) => item.id !== itemId)
  );
}

let localCounter = 0;

/** Create a client-side context item id (the backend accepts arbitrary ids). */
export function newItemId(): string {
  localCounter += 1;
  return `local-${Date.now().toString(36)}-${localCounter}`;
}

export function newItem(partial: Partial<ContextItem> = {}): ContextItem {
  return {
    id: partial.id ?? newItemId(),
    summary: partial.summary ?? "",
    confidence: partial.confidence ?? "medium",
    evidence: partial.evidence ?? [],
    status: partial.status ?? "uncertain",
    kind: partial.kind ?? "derived",
  };
}

export const CONFIDENCE_OPTIONS: ContextConfidence[] = ["high", "medium", "low"];
export const STATUS_OPTIONS: ContextStatus[] = ["active", "resolved", "uncertain"];
export const KIND_OPTIONS: ContextItemKind[] = ["observed", "derived", "inferred"];

export function evidenceRefs(item: ContextItem): EvidenceRef[] {
  return item.evidence ?? [];
}
