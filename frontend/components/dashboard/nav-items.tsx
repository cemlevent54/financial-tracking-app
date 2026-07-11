"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  LayoutDashboard,
  ArrowLeftRight,
  CalendarDays,
  PieChart,
  TrendingUp,
  CreditCard,
  Landmark,
  Bell,
  Settings,
  type LucideIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";

type NavItem = { href: string; label: string; icon: LucideIcon; soon?: boolean };

export const navItems: NavItem[] = [
  { href: "/dashboard", label: "Panel", icon: LayoutDashboard },
  { href: "/gelir-gider", label: "Gelir & Gider", icon: ArrowLeftRight, soon: true },
  { href: "/takvim", label: "Takvim", icon: CalendarDays, soon: true },
  { href: "/harcamalar", label: "Harcamalar", icon: PieChart, soon: true },
  { href: "/portfoy", label: "Portföy", icon: TrendingUp, soon: true },
  { href: "/borclar", label: "Borçlar", icon: CreditCard, soon: true },
  { href: "/net-varlik", label: "Net Varlık", icon: Landmark, soon: true },
  { href: "/bildirimler", label: "Bildirimler", icon: Bell, soon: true },
  { href: "/ayarlar", label: "Ayarlar", icon: Settings, soon: true },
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
