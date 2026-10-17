"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Logo } from "@/components/logo";
import { ModeToggle } from "@/components/mode-toggle";
import { CurrencyToggle } from "@/components/currency-toggle";
import { LanguageToggle } from "@/components/language-toggle";
import { useI18n } from "@/lib/i18n/i18n-context";
import { NotificationBell } from "@/components/notifications/notification-bell";
import { isNavActive, navItems } from "@/components/dashboard/nav-items";
import { UserMenu } from "@/components/dashboard/user-menu";

export function Topbar() {
  const pathname = usePathname();
  const { t } = useI18n();
  const title = t(navItems.find((i) => isNavActive(pathname, i.href))?.label ?? "nav.dashboard");

  return (
    <header className="sticky top-0 z-20 flex h-16 items-center gap-3 border-b bg-background/70 px-4 backdrop-blur-xl lg:px-8">
      {/* Mobilde gezinme alt menüde; üstte sadece logo */}
      <Link href="/dashboard" className="lg:hidden" aria-label={t("nav.dashboard")}>
        <Logo className="[&>span:last-child]:hidden" />
      </Link>

      {/* Dar ekranda başlık yerine logo; sayfa başlığı içerikte zaten var */}
      <h1 className="hidden font-display text-lg font-semibold tracking-tight sm:block">{title}</h1>

      <div className="ml-auto flex items-center gap-1">
        <LanguageToggle className="hidden sm:flex" />
        <CurrencyToggle />
        <NotificationBell />
        <span className="hidden sm:inline-flex">
          <ModeToggle />
        </span>
        <UserMenu />
      </div>
    </header>
  );
}
