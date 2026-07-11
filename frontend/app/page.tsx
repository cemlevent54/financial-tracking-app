import Link from "next/link";
import {
  ArrowRight,
  CreditCard,
  LineChart,
  Landmark,
  Wallet,
  ShieldCheck,
  CalendarDays,
} from "lucide-react";
import { Logo } from "@/components/logo";
import { ModeToggle } from "@/components/mode-toggle";
import { Button } from "@/components/ui/button";
import { HeroPreview } from "@/components/landing/hero-preview";

const features = [
  {
    icon: Wallet,
    color: "text-finance-income",
    title: "Gelir & Gider",
    desc: "Her işlemi kategori, hesap ve tarihiyle kaydet. Tekrarlayan ödemeler otomatik oluşsun.",
  },
  {
    icon: CreditCard,
    color: "text-finance-debt",
    title: "Kredi Kartı Borcu",
    desc: "Her ekstre yeni bir satır. Borç trendini gör, son ödeme gününü kaçırma.",
  },
  {
    icon: LineChart,
    color: "text-finance-stock",
    title: "Yatırım Portföyü",
    desc: "BES, fon, hisse, döviz ve kıymetli maden. Değeri sen gir, kırılımı biz çizelim.",
  },
  {
    icon: Landmark,
    color: "text-primary",
    title: "Net Varlık",
    desc: "Nakit + yatırım − borç. Aylık anlık görüntülerle zaman içinde nasıl büyüdüğünü izle.",
  },
];

export default function Home() {
  return (
    <div className="relative flex min-h-dvh flex-col">
      {/* Nav */}
      <header className="sticky top-0 z-40 border-b bg-background/70 backdrop-blur-xl">
        <div className="container flex h-16 items-center justify-between">
          <Logo />
          <nav className="hidden items-center gap-8 text-sm text-muted-foreground md:flex">
            <a href="#ozellikler" className="transition-colors hover:text-foreground">
              Özellikler
            </a>
            <a href="#ilkeler" className="transition-colors hover:text-foreground">
              İlkeler
            </a>
          </nav>
          <div className="flex items-center gap-2">
            <ModeToggle />
            <Button variant="ghost" asChild>
              <Link href="/login">Giriş yap</Link>
            </Button>
            <Button asChild>
              <Link href="/register">Kayıt ol</Link>
            </Button>
          </div>
        </div>
      </header>

      {/* Hero */}
      <section className="relative overflow-hidden">
        <div className="grid-texture pointer-events-none absolute inset-0" />
        <div
          className="pointer-events-none absolute left-1/2 top-[-10%] h-[420px] w-[720px] -translate-x-1/2 rounded-full opacity-30 blur-3xl"
          style={{ background: "radial-gradient(closest-side, hsl(var(--primary)), transparent)" }}
        />
        <div className="container relative grid items-center gap-12 py-20 lg:grid-cols-2 lg:py-28">
          <div>
            <span className="inline-flex items-center gap-2 rounded-full border bg-card/60 px-3 py-1 text-xs font-medium text-muted-foreground backdrop-blur">
              <span className="h-1.5 w-1.5 rounded-full bg-primary" />
              Kişisel finans · tek panel
            </span>
            <h1 className="mt-6 font-display text-5xl font-semibold leading-[1.05] tracking-tight sm:text-6xl">
              Paranın tamamı,
              <br />
              <span className="text-primary">tek bir sakin ekranda.</span>
            </h1>
            <p className="mt-6 max-w-md text-lg text-muted-foreground">
              Gelir, gider, kredi kartı ve yatırımlarını aynı yerde topla. Dağınık
              tablolar yerine; net varlığını tek bakışta gör.
            </p>
            <div className="mt-8 flex flex-wrap items-center gap-3">
              <Button size="lg" asChild>
                <Link href="/register">
                  Ücretsiz başla
                  <ArrowRight className="ml-1 h-4 w-4" />
                </Link>
              </Button>
              <Button size="lg" variant="outline" asChild>
                <Link href="/dashboard">Canlı demoyu gör</Link>
              </Button>
            </div>
            <p className="mt-4 text-xs text-muted-foreground">
              Kredi kartı gerekmez · Verin sana ait, çok kullanıcılı ve izole.
            </p>
          </div>

          <div className="lg:pl-8">
            <HeroPreview />
          </div>
        </div>
      </section>

      {/* Özellikler */}
      <section id="ozellikler" className="border-t bg-muted/30">
        <div className="container py-20">
          <div className="max-w-2xl">
            <h2 className="font-display text-3xl font-semibold tracking-tight">
              Dört başlık, tek akış
            </h2>
            <p className="mt-3 text-muted-foreground">
              Her modül aynı mantıkla çalışır: kaydı gir, geçmişi koru, kırılımı gör.
            </p>
          </div>
          <div className="mt-12 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {features.map((f) => (
              <div
                key={f.title}
                className="group rounded-xl border bg-card p-6 transition-colors hover:border-primary/40"
              >
                <div className="grid h-11 w-11 place-items-center rounded-lg border bg-background">
                  <f.icon className={`h-5 w-5 ${f.color}`} />
                </div>
                <h3 className="mt-5 font-medium">{f.title}</h3>
                <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
                  {f.desc}
                </p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* İlkeler */}
      <section id="ilkeler" className="container py-20">
        <div className="grid gap-6 md:grid-cols-3">
          {[
            {
              icon: CalendarDays,
              title: "Her kayıt yeni satır",
              desc: "Bakiye ve yatırım değerleri güncellenmez, tarih damgalı yeni satır olarak eklenir. Geçmiş hep durur.",
            },
            {
              icon: LineChart,
              title: "İki para birimi",
              desc: "TRY ve USD birlikte. Kurları sen gir ya da otomatik çek; net varlık TRY üzerinden birleşir.",
            },
            {
              icon: ShieldCheck,
              title: "Denetlenebilir",
              desc: "Tüm değişiklikler audit kaydına düşer. API anahtarıyla dışarıdan erişim de aynı kurallara tabidir.",
            },
          ].map((p) => (
            <div key={p.title} className="rounded-xl border bg-card p-6">
              <p.icon className="h-5 w-5 text-primary" />
              <h3 className="mt-4 font-medium">{p.title}</h3>
              <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
                {p.desc}
              </p>
            </div>
          ))}
        </div>
      </section>

      {/* CTA */}
      <section className="border-t">
        <div className="container flex flex-col items-center gap-6 py-20 text-center">
          <h2 className="max-w-xl font-display text-3xl font-semibold tracking-tight sm:text-4xl">
            Bugünkü dağınıklığı bir panele çevir.
          </h2>
          <Button size="lg" asChild>
            <Link href="/register">
              Hesabını oluştur
              <ArrowRight className="ml-1 h-4 w-4" />
            </Link>
          </Button>
        </div>
      </section>

      <footer className="border-t">
        <div className="container flex flex-col items-center justify-between gap-4 py-8 text-sm text-muted-foreground sm:flex-row">
          <Logo />
          <p>© {new Date().getFullYear()} Finans · Kişisel kullanım için.</p>
        </div>
      </footer>
    </div>
  );
}
