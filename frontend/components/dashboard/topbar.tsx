"use client";

import { useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { Menu } from "lucide-react";
import { Logo } from "@/components/logo";
import { ModeToggle } from "@/components/mode-toggle";
import { CurrencyToggle } from "@/components/currency-toggle";
import { NavItems, navItems } from "@/components/dashboard/nav-items";
import { UserMenu } from "@/components/dashboard/user-menu";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetTrigger, SheetTitle } from "@/components/ui/sheet";

export function Topbar() {
  const [open, setOpen] = useState(false);
  const pathname = usePathname();
  const title = navItems.find((i) => i.href === pathname)?.label ?? "Panel";

  return (
    <header className="sticky top-0 z-20 flex h-16 items-center gap-3 border-b bg-background/70 px-4 backdrop-blur-xl lg:px-8">
      {/* Mobil menü */}
      <Sheet open={open} onOpenChange={setOpen}>
        <SheetTrigger asChild>
          <Button variant="ghost" size="icon" className="lg:hidden" aria-label="Menü">
            <Menu className="h-5 w-5" />
          </Button>
        </SheetTrigger>
        <SheetContent side="left" className="w-72 p-0">
          <SheetTitle className="sr-only">Gezinme</SheetTitle>
          <div className="flex h-16 items-center border-b px-6">
            <Link href="/" onClick={() => setOpen(false)}>
              <Logo />
            </Link>
          </div>
          <div className="px-3 py-4">
            <NavItems onNavigate={() => setOpen(false)} />
          </div>
        </SheetContent>
      </Sheet>

      <h1 className="font-display text-lg font-semibold tracking-tight">{title}</h1>

      <div className="ml-auto flex items-center gap-1">
        <CurrencyToggle />
        <ModeToggle />
        <UserMenu />
      </div>
    </header>
  );
}
