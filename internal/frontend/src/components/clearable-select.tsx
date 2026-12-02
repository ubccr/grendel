import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectSeparator,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { X } from "lucide-react";

type Option = { value: string; label: string };

// ClearableSelect starts empty, and once a value is picked an × puts it back to empty. lead is set apart above the other options, for a choice like clearing the field
export function ClearableSelect({
  id,
  value,
  onChange,
  options,
  lead,
  disabled,
  clearLabel = "Leave unchanged",
}: {
  id: string;
  value: string | null;
  onChange: (v: string | null) => void;
  options: Option[];
  lead?: Option;
  disabled?: boolean;
  clearLabel?: string;
}) {
  return (
    <div className="relative">
      <Select
        value={value}
        onValueChange={(v) => onChange(v ?? null)}
        items={lead ? [lead, ...options] : options}
        disabled={disabled}
      >
        <SelectTrigger id={id} className="w-full">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {lead && (
            <>
              <SelectItem value={lead.value}>{lead.label}</SelectItem>
              <SelectSeparator />
            </>
          )}
          {options.map((o) => (
            <SelectItem key={o.value} value={o.value}>
              {o.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {value !== null && (
        <Button
          variant="ghost"
          size="icon-xs"
          aria-label={clearLabel}
          className="absolute top-1/2 right-8 -translate-y-1/2 text-muted-foreground"
          onClick={() => onChange(null)}
        >
          <X />
        </Button>
      )}
    </div>
  );
}
