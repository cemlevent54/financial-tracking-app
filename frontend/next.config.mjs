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
  ["/audit-loglar", "/ayarlar?tab=hesap-gecmisi"],
  ["/bildirimler", "/dashboard"],
];

/** @type {import('next').NextConfig} */
const nextConfig = {
  async redirects() {
    return legacyRedirects.map(([source, destination]) => ({
      source,
      destination,
      permanent: false,
    }));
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
