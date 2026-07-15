"use client";

import { useState } from "react";
import { CalendarRange } from "lucide-react";
import { Button } from "@/components/ui/button";
import { DatePicker } from "@/components/ui/date-picker";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { cn } from "@/lib/utils";
import { RANGE_PRESETS, type RangePreset } from "@/lib/date-range";

interface DashboardRangePickerProps {
  preset: RangePreset;
  from: string;
  to: string;
  onChange: (preset: RangePreset, from: string, to: string) => void;
}

export function DashboardRangePicker({ preset, from, to, onChange }: DashboardRangePickerProps) {
  const [open, setOpen] = useState(false);
  const [draftFrom, setDraftFrom] = useState(from);
  const [draftTo, setDraftTo] = useState(to);

  function openCustom() {
    setDraftFrom(from);
    setDraftTo(to);
    setOpen(true);
  }

  function applyCustom() {
    onChange("custom", draftFrom, draftTo);
    setOpen(false);
  }

  return (
    <div className="flex flex-wrap gap-1 rounded-md border p-1">
      {RANGE_PRESETS.filter((p) => p.value !== "custom").map((p) => (
        <Button
          key={p.value}
          size="sm"
          variant={preset === p.value ? "default" : "ghost"}
          onClick={() => onChange(p.value, "", "")}
        >
          {p.label}
        </Button>
      ))}
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <Button
            size="sm"
            variant={preset === "custom" ? "default" : "ghost"}
            onClick={openCustom}
            className={cn(preset === "custom" && "pr-2")}
          >
            <CalendarRange className="h-4 w-4" />
            {preset === "custom" ? `${from} – ${to}` : "Tarih Aralığı"}
          </Button>
        </PopoverTrigger>
        <PopoverContent className="w-auto p-3" align="end">
          <div className="flex flex-col gap-3">
            <div className="grid grid-cols-2 gap-2">
              <div className="space-y-1">
                <p className="text-xs text-muted-foreground">Başlangıç</p>
                <DatePicker value={draftFrom} onChange={setDraftFrom} />
              </div>
              <div className="space-y-1">
                <p className="text-xs text-muted-foreground">Bitiş</p>
                <DatePicker value={draftTo} onChange={setDraftTo} />
              </div>
            </div>
            <Button size="sm" onClick={applyCustom} disabled={!draftFrom || !draftTo}>
              Uygula
            </Button>
          </div>
        </PopoverContent>
      </Popover>
    </div>
  );
}
