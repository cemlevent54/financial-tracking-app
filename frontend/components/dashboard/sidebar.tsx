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
    </aside>
  );
}
