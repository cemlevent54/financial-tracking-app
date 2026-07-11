import Link from "next/link";
import { Check } from "lucide-react";
import { Logo } from "@/components/logo";
import { ModeToggle } from "@/components/mode-toggle";

const points = [
  "Gelir, gider, kredi kartı ve yatırım tek panelde",
  "Her kayıt tarih damgalı — geçmişin hep korunur",
  "Net varlığın zaman içinde nasıl büyüdüğünü gör",
];

export function AuthShell({
  title,
  subtitle,
  children,
}: {
  title: string;
  subtitle: string;
  children: React.ReactNode;
}) {
  return (
    <div className="grid min-h-dvh lg:grid-cols-2">
      {/* Marka paneli */}
      <div className="relative hidden overflow-hidden border-r bg-muted/30 lg:block">
        <div className="grid-texture pointer-events-none absolute inset-0" />
        <div
          className="pointer-events-none absolute bottom-[-20%] left-[-10%] h-[500px] w-[500px] rounded-full opacity-25 blur-3xl"
          style={{ background: "radial-gradient(closest-side, hsl(var(--primary)), transparent)" }}
        />
        <div className="relative flex h-full flex-col justify-between p-12">
          <Link href="/">
            <Logo />
          </Link>
          <div>
            <h2 className="max-w-sm font-display text-4xl font-semibold leading-tight tracking-tight">
              Paranın tamamı, tek bir sakin ekranda.
            </h2>
            <ul className="mt-8 space-y-3">
              {points.map((p) => (
                <li key={p} className="flex items-start gap-3 text-sm text-muted-foreground">
                  <span className="mt-0.5 grid h-5 w-5 shrink-0 place-items-center rounded-full bg-primary/15 text-primary">
                    <Check className="h-3 w-3" />
                  </span>
                  {p}
                </li>
              ))}
            </ul>
          </div>
          <p className="text-xs text-muted-foreground">
            © {new Date().getFullYear()} Finans
          </p>
        </div>
      </div>

      {/* Form paneli */}
      <div className="relative flex items-center justify-center p-6">
        <div className="absolute right-6 top-6">
          <ModeToggle />
        </div>
        <div className="w-full max-w-sm">
          <div className="mb-8 lg:hidden">
            <Link href="/">
              <Logo />
            </Link>
          </div>
          <h1 className="font-display text-2xl font-semibold tracking-tight">
            {title}
          </h1>
          <p className="mt-1.5 text-sm text-muted-foreground">{subtitle}</p>
          <div className="mt-8">{children}</div>
        </div>
      </div>
    </div>
  );
}
