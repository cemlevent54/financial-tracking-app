"use client";

import { Languages, LogOut, Moon, Sun, User as UserIcon } from "lucide-react";
import { useTheme } from "next-themes";
import { useAuth } from "@/lib/auth-context";
import { useI18n } from "@/lib/i18n/i18n-context";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

function initials(name?: string) {
  if (!name) return "?";
  return name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase())
    .join("");
}

export function UserMenu() {
  const { user, logout } = useAuth();
  const { resolvedTheme, setTheme } = useTheme();
  const { locale, setLocale, t } = useI18n();
  const isDark = resolvedTheme === "dark";
  const name = user?.name ?? t("user.guest");
  const email = user?.email ?? t("user.notSignedIn");
  const otherLocale = locale === "tr" ? "en" : "tr";

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" className="h-9 gap-2 px-2">
          <Avatar className="h-7 w-7">
            <AvatarFallback className="bg-primary/15 text-xs font-medium text-primary">
              {initials(user?.name)}
            </AvatarFallback>
          </Avatar>
          <span className="hidden text-sm font-medium sm:inline">{name}</span>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-56">
        <DropdownMenuLabel className="flex flex-col">
          <span>{name}</span>
          <span className="text-xs font-normal text-muted-foreground">{email}</span>
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuItem disabled>
          <UserIcon className="mr-2 h-4 w-4" />
          {t("user.account")}
        </DropdownMenuItem>
        {/* Mobilde üst bardaki tema butonu gizli; tema buradan değişir */}
        <DropdownMenuItem className="sm:hidden" onClick={() => setTheme(isDark ? "light" : "dark")}>
          {isDark ? <Sun className="mr-2 h-4 w-4" /> : <Moon className="mr-2 h-4 w-4" />}
          {isDark ? t("user.lightTheme") : t("user.darkTheme")}
        </DropdownMenuItem>
        {/* Mobilde üst bardaki dil anahtarı gizli; dil buradan değişir */}
        <DropdownMenuItem className="sm:hidden" onClick={() => setLocale(otherLocale)}>
          <Languages className="mr-2 h-4 w-4" />
          {t(`language.${otherLocale}`)}
        </DropdownMenuItem>
        <DropdownMenuItem onClick={logout} className="text-destructive focus:text-destructive">
          <LogOut className="mr-2 h-4 w-4" />
          {t("user.logout")}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
