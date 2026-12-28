// Menü sadeleştirmesiyle kaldırılan sayfaların eski adresleri, yeni
// sekmeli sayfalara yönlendirilir (yer imleri / PWA kısayolları kırılmasın).
const legacyRedirects = [
  ["/portfoy", "/varliklarim"],
  ["/borclar", "/varliklarim?tab=borclar"],
  ["/net-varlik", "/varliklarim"],
  ["/harcamalar", "/raporlar?tab=harcamalar"],
  ["/aylik-genel-bakis", "/raporlar"],
  ["/takvim", "/islemler?tab=takvim"],
  ["/islemler/tekrarlayan", "/islemler?tab=tekrarlayan"],
  ["/audit-loglar", "/ayarlar?tab=baglantilar"],
  ["/bildirimler", "/dashboard"],
];

// Kaldırılan sekmeler: [sayfa, eski tab, yeni adres]. Hedefte `tab` açıkça
// yazılır; yazılmazsa Next eski `?tab=` değerini hedefe taşır.
const legacyTabRedirects = [
  ["/ayarlar", "bildirimler", "/ayarlar?tab=baglantilar"],
  ["/ayarlar", "entegrasyonlar", "/ayarlar?tab=baglantilar"],
  ["/ayarlar", "hesap-gecmisi", "/ayarlar?tab=baglantilar"],
  ["/raporlar", "net-varlik", "/varliklarim?tab=portfoy"],
];

/** @type {import('next').NextConfig} */
const nextConfig = {
  // Docker imajı yalnızca gereken dosyalarla çalışsın; `next start` etkilenmez.
  output: process.env.NEXT_OUTPUT === "standalone" ? "standalone" : undefined,
  async redirects() {
    return [
      ...legacyRedirects.map(([source, destination]) => ({
        source,
        destination,
        permanent: false,
      })),
      ...legacyTabRedirects.map(([source, tab, destination]) => ({
        source,
        has: [{ type: "query", key: "tab", value: tab }],
        destination,
        permanent: false,
      })),
    ];
  },
  async headers() {
    return [
      {
        // Service worker her zaman tazelensin; eski sw.js önbellekte takılı kalmasın.
        source: "/sw.js",
        headers: [
          { key: "Cache-Control", value: "no-cache, no-store, must-revalidate" },
          { key: "Content-Type", value: "application/javascript; charset=utf-8" },
        ],
      },
    ];
  },
};

export default nextConfig;
