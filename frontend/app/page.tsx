import { NumberTicker } from "@/components/magicui/number-ticker";

export default function Home() {
  return (
    <main className="p-6 font-sans">
      <h1 className="text-2xl font-bold">finans-app-frontend</h1>
      <p className="text-slate-500">
        Next.js + Tailwind + Magic UI iskeleti (port 8000).
      </p>
      <div className="mt-4 text-4xl font-semibold">
        ₺<NumberTicker value={12500} />
      </div>
    </main>
  );
}
