import Link from "next/link";
import { Logo } from "@/components/logo";
import { NavItems } from "@/components/dashboard/nav-items";

export function Sidebar() {
  return (
    <aside className="fixed inset-y-0 left-0 z-30 hidden w-64 flex-col border-r bg-card/40 lg:flex">
      <div className="flex h-16 items-center border-b px-6">
        <Link href="/">
          <Logo />
        </Link>
      </div>
      <div className="flex-1 overflow-y-auto px-3 py-4">
        <NavItems />
      </div>
      <div className="border-t p-4">
        <p className="rounded-lg bg-muted/50 px-3 py-2 text-xs text-muted-foreground">
          Faz 1 · MVP — modüller sırayla açılıyor.
        </p>
      </div>
    </aside>
  );
}
