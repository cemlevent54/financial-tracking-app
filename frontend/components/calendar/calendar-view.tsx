"use client";

import { useEffect, useMemo, useState } from "react";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { calendarApi, type CalendarDays, type CalendarEntry } from "@/lib/api/calendar";
import { useAuth } from "@/lib/auth-context";
import { CalendarSkeleton } from "@/components/ui/skeletons";

const monthNames = [
  "Ocak",
  "Şubat",
  "Mart",
  "Nisan",
  "Mayıs",
  "Haziran",
  "Temmuz",
  "Ağustos",
  "Eylül",
  "Ekim",
  "Kasım",
  "Aralık",
];
const weekDays = ["Pzt", "Sal", "Çar", "Per", "Cum", "Cmt", "Paz"];

function dotClass(entry: CalendarEntry) {
  if (entry.type === "credit_card_due") return "bg-finance-debt";
  if (entry.type === "dividend") return "bg-finance-stock";
  if (entry.is_recurring) return "bg-finance-subscription";
  if (entry.type === "transfer") return "bg-finance-transfer";
  return entry.type === "income" ? "bg-finance-income" : "bg-finance-expense";
}

function amountClass(entry: CalendarEntry) {
  if (entry.type === "credit_card_due") return "text-finance-debt";
  if (entry.type === "dividend") return "text-finance-stock";
  if (entry.is_recurring) return "text-finance-subscription";
  if (entry.type === "transfer") return "text-finance-transfer";
  return entry.type === "income" ? "text-finance-income" : "text-finance-expense";
}

function formatMoney(value: number, currency: CalendarEntry["currency"]) {
  return new Intl.NumberFormat("tr-TR", {
    style: "currency",
    currency,
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
}

function pad(n: number) {
  return n.toString().padStart(2, "0");
}

export function CalendarView() {
  const { accessToken } = useAuth();
  const today = useMemo(() => new Date(), []);
  const todayKey = `${today.getFullYear()}-${pad(today.getMonth() + 1)}-${pad(today.getDate())}`;

  const [year, setYear] = useState(today.getFullYear());
  const [month, setMonth] = useState(today.getMonth() + 1);
  const [days, setDays] = useState<CalendarDays>({});
  const [loading, setLoading] = useState(true);
  const [selectedDate, setSelectedDate] = useState<string | null>(todayKey);

  useEffect(() => {
    if (!accessToken) return;
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken, year, month]);

  async function load() {
    if (!accessToken) return;
    setLoading(true);
    try {
      const res = await calendarApi.get(accessToken, year, month);
      setDays(res?.data ?? {});
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Takvim yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  function goPrev() {
    if (month === 1) {
      setMonth(12);
      setYear((y) => y - 1);
    } else {
      setMonth((m) => m - 1);
    }
  }

  function goNext() {
    if (month === 12) {
      setMonth(1);
      setYear((y) => y + 1);
    } else {
      setMonth((m) => m + 1);
    }
  }

  const cells = useMemo(() => {
    const firstDay = new Date(year, month - 1, 1);
    const daysInMonth = new Date(year, month, 0).getDate();
    const leading = (firstDay.getDay() + 6) % 7; // Pazartesi=0

    const list: { date: string | null; day: number | null }[] = [];
    for (let i = 0; i < leading; i++) list.push({ date: null, day: null });
    for (let d = 1; d <= daysInMonth; d++) {
      list.push({ date: `${year}-${pad(month)}-${pad(d)}`, day: d });
    }
    return list;
  }, [year, month]);

  const selectedEntries = selectedDate ? (days[selectedDate] ?? []) : [];

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader className="flex flex-row items-center justify-between space-y-0">
          <CardTitle>
            {monthNames[month - 1]} {year}
          </CardTitle>
          <div className="flex gap-1">
            <Button size="icon" variant="ghost" onClick={goPrev}>
              <ChevronLeft className="h-4 w-4" />
            </Button>
            <Button size="icon" variant="ghost" onClick={goNext}>
              <ChevronRight className="h-4 w-4" />
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          {loading ? (
            <CalendarSkeleton />
          ) : (
            <div className="grid grid-cols-7 gap-1 text-center text-xs text-muted-foreground">
              {weekDays.map((w) => (
                <div key={w} className="pb-2 font-medium">
                  {w}
                </div>
              ))}
              {cells.map((cell, idx) => {
                if (!cell.date) return <div key={idx} />;
                const entries = days[cell.date] ?? [];
                const isSelected = cell.date === selectedDate;
                const isToday = cell.date === todayKey;
                return (
                  <button
                    key={cell.date}
                    type="button"
                    onClick={() => setSelectedDate(cell.date)}
                    className={`flex flex-col items-center gap-1 rounded-lg border py-2 text-sm transition-colors ${
                      isSelected
                        ? "border-primary bg-primary/10"
                        : "border-transparent hover:bg-muted"
                    }`}
                  >
                    <span className={isToday ? "font-semibold text-primary" : ""}>
                      {cell.day}
                    </span>
                    {entries.length > 0 && (
                      <span className="flex gap-0.5">
                        {entries.slice(0, 3).map((e, i) => (
                          <span key={i} className={`h-1.5 w-1.5 rounded-full ${dotClass(e)}`} />
                        ))}
                      </span>
                    )}
                  </button>
                );
              })}
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>
            {selectedDate
              ? new Date(selectedDate).toLocaleDateString("tr-TR", {
                  day: "numeric",
                  month: "long",
                  year: "numeric",
                })
              : "Bir gün seç"}
          </CardTitle>
        </CardHeader>
        <CardContent>
          {selectedEntries.length === 0 ? (
            <p className="text-sm text-muted-foreground">Bu günde kayıt yok.</p>
          ) : (
            <ul className="divide-y">
              {selectedEntries.map((e) => (
                <li key={e.id} className="flex items-center gap-3 py-2">
                  <span className={`h-2.5 w-2.5 shrink-0 rounded-full ${dotClass(e)}`} />
                  <span className="text-sm font-medium">{e.title}</span>
                  {e.projected && (
                    <Badge variant="secondary" className="text-xs">
                      Planlanan
                    </Badge>
                  )}
                  <span
                    className={`ml-auto text-sm font-medium tabular-nums ${amountClass(e)}`}
                  >
                    {e.type === "income" ||
                    e.type === "dividend" ||
                    (e.type === "transfer" && e.transfer_direction === "in")
                      ? "+"
                      : e.type === "credit_card_due"
                        ? ""
                        : "-"}
                    {formatMoney(e.amount, e.currency)}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
