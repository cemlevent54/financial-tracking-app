"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  LayoutDashboard,
  ArrowLeftRight,
  Repeat,
  CalendarDays,
  PieChart,
  TrendingUp,
  CreditCard,
  Landmark,
  BarChart3,
  Bell,
  Settings,
  ScrollText,
  Activity,
  type LucideIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";

type NavItem = { href: string; label: string; icon: LucideIcon; soon?: boolean };

export const navItems: NavItem[] = [
  { href: "/dashboard", label: "Panel", icon: LayoutDashboard },
  { href: "/islemler", label: "İşlemler", icon: ArrowLeftRight },
  { href: "/islemler/tekrarlayan", label: "Tekrarlayan Kurallar", icon: Repeat },
  { href: "/takvim", label: "Takvim", icon: CalendarDays },
  { href: "/harcamalar", label: "Harcamalar", icon: PieChart },
  { href: "/aylik-genel-bakis", label: "Aylık Genel Bakış", icon: BarChart3 },
  { href: "/portfoy", label: "Portföy", icon: TrendingUp },
  { href: "/borclar", label: "Borçlar", icon: CreditCard },
  { href: "/net-varlik", label: "Net Varlık", icon: Landmark },
  { href: "/bildirimler", label: "Bildirimler", icon: Bell },
  { href: "/audit-loglar", label: "Audit Loglar", icon: ScrollText },
  { href: "/ayarlar", label: "Ayarlar", icon: Settings },
  { href: "/test-finnhub", label: "Finnhub Test", icon: Activity },
];

export function NavItems({ onNavigate }: { onNavigate?: () => void }) {
  const pathname = usePathname();

  return (
    <nav className="flex flex-col gap-1">
      {navItems.map((item) => {
        const active = pathname === item.href;

        if (item.soon) {
          return (
            <span
              key={item.href}
              className="flex cursor-default items-center gap-3 rounded-lg px-3 py-2 text-sm text-muted-foreground/60"
              title="Yakında"
            >
              <item.icon className="h-[18px] w-[18px]" />
              {item.label}
              <span className="ml-auto rounded-full border px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground/70">
                yakında
              </span>
            </span>
          );
        }

        return (
          <Link
            key={item.href}
            href={item.href}
            onClick={onNavigate}
            className={cn(
              "flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors",
              active
                ? "bg-primary/10 text-primary"
                : "text-muted-foreground hover:bg-muted hover:text-foreground",
            )}
          >
            <item.icon className="h-[18px] w-[18px]" />
            {item.label}
          </Link>
        );
      })}
    </nav>
  );
}
