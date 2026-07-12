import { CalendarView } from "@/components/calendar/calendar-view";

export default function TakvimPage() {
  return (
    <div className="mx-auto max-w-4xl space-y-6">
      <div>
        <h2 className="font-display text-2xl font-semibold tracking-tight">Takvim</h2>
        <p className="text-sm text-muted-foreground">
          Aylık gelir, gider ve kredi kartı ödeme takvimi.
        </p>
      </div>
      <CalendarView />
    </div>
  );
}
