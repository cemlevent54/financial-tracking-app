"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { Sidebar } from "@/components/dashboard/sidebar";
import { Topbar } from "@/components/dashboard/topbar";
import { BottomNav } from "@/components/dashboard/nav-items";
import { useAuth } from "@/lib/auth-context";
import { CurrencyDisplayProvider } from "@/lib/currency-display-context";
import { AppShellSkeleton } from "@/components/ui/skeletons";

export default function AppLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const { accessToken, isLoading } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!isLoading && !accessToken) {
      router.replace("/login");
    }
  }, [isLoading, accessToken, router]);

  // Auth durumu netleşene ya da kullanıcı login'e yönlendirilene kadar
  // korumalı sayfa içeriği yerine uygulama kabuğunun iskeleti gösterilir.
  if (isLoading || !accessToken) {
    return <AppShellSkeleton />;
  }

  return (
    <CurrencyDisplayProvider>
      <div className="min-h-dvh">
        <Sidebar />
        <div className="flex min-h-dvh flex-col lg:pl-64">
          <Topbar />
          {/* pb: mobil alt menünün altında içerik kalmasın */}
          <main className="flex-1 p-4 pb-24 lg:p-8">{children}</main>
        </div>
        <BottomNav />
      </div>
    </CurrencyDisplayProvider>
  );
}
