import type { ContextItem, DevelopmentContext, EvidenceRef } from "@schemas/context";
import { Plus } from "lucide-react";
import Card from "../common/Card";
import Badge from "../common/Badge";
import ContextItemEditor from "./ContextItemEditor";
import {
  sectionItems,
  SECTION_HINTS,
  SECTION_TITLES,
  updateSection,
  type SectionKey,
} from "../../lib/context";

interface ContextSectionProps {
  section: SectionKey;
  context: DevelopmentContext;
  onChange: (next: DevelopmentContext) => void;
  onViewEvidence: (ref: EvidenceRef, item: ContextItem) => void;
  onAddItem: (section: SectionKey) => void;
}

/**
 * One of the ten editable context sections: heading + item editors.
 */
export default function ContextSection({
  section,
  context,
  onChange,
  onViewEvidence,
  onAddItem,
}: ContextSectionProps) {
  const items = sectionItems(context, section);

  const handleItemChange = (itemId: string, patch: Partial<ContextItem>) => {
    onChange(
      updateSection(
        context,
        section,
        items.map((item) => (item.id === itemId ? { ...item, ...patch } : item))
      )
    );
  };

  const handleRemove = (itemId: string) => {
    onChange(updateSection(context, section, items.filter((item) => item.id !== itemId)));
  };

  return (
    <Card
      title={titleFor(section)}
      description={SECTION_HINTS[section]}
      bodyClassName="p-4 space-y-2"
      className="scroll-mt-20"
    >
      {items.length === 0 && (
        <p className="rounded-md border border-dashed border-border-strong px-3 py-4 text-center text-xs text-fg-faint">
          No items in this section yet.
        </p>
      )}
      {items.map((item, index) => (
        <ContextItemEditor
          key={item.id}
          item={item}
          index={index}
          onChange={(patch) => handleItemChange(item.id, patch)}
          onRemove={() => handleRemove(item.id)}
          onViewEvidence={onViewEvidence}
        />      ))}
      <button
        type="button"
        className="inline-flex w-full items-center justify-center gap-1.5 rounded-md border border-dashed border-border-strong px-3 py-2 text-xs font-medium text-fg-muted transition-colors hover:border-accent hover:text-accent"
        onClick={() => onAddItem(section)}
      >
        <Plus className="h-3.5 w-3.5" /> Add item
      </button>
    </Card>
  );
}

function titleFor(section: SectionKey) {
  return (
    <span className="inline-flex items-center gap-2">
      {SECTION_TITLES[section]}
      <Badge tone="neutral">{section}</Badge>
    </span>
  );
}
