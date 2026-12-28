/**
 * Duman testinin sayfa, sekme ve yönlendirme beklentileri.
 * Menü ya da sekmeler değişince yalnızca bu dosya güncellenir.
 */
export interface TabSpec {
  key: string;
  label: string;
  /** Sekme açılınca görünmesi gereken kart başlıkları ya da açıklamaları. */
  content: string[];
}

export interface PageSpec {
  path: string;
  /** Sayfa içindeki h2 başlığı. */
  heading: string;
  /** Sekmesiz sayfada görünmesi gereken başlıklar. */
  content?: string[];
  /** İlk sekme varsayılandır (URL'de `?tab=` olmadan açılır). */
  tabs: TabSpec[];
}

export interface RedirectSpec {
  from: string;
  path: string;
  /** Beklenen aktif sekme; varsayılan sekmede URL'de `tab` aranmaz. */
  tab?: string;
}

export const pages: PageSpec[] = [
  {
    path: "/dashboard",
    heading: "Merhaba",
    content: ["AI Portföy Yorumcusu", "Net Varlık Trendi", "Gider Kırılımı", "Finansal Hedefmetre", "Yaklaşan Ödemeler"],
    tabs: [],
  },
  {
    path: "/islemler",
    heading: "İşlemler",
    tabs: [
      { key: "liste", label: "Liste", content: ["Gelir ve gider kayıtları."] },
      { key: "takvim", label: "Takvim", content: [] },
      { key: "tekrarlayan", label: "Tekrarlayan", content: ["Tekrarlayan Kurallar"] },
    ],
  },
  {
    path: "/varliklarim",
    heading: "Varlıklarım",
    tabs: [
      { key: "portfoy", label: "Portföy", content: ["Net Varlık", "Net Varlık Trendi", "Yatırımlar", "Portföy Geçmişi", "Fiyat Alarmları"] },
      { key: "nakit", label: "Nakit", content: ["Net Varlık Trendi", "Hesaplar"] },
      { key: "borclar", label: "Kartlar ve Borçlar", content: ["Net Varlık Trendi", "Kredi Kartları", "Genel Borçlar"] },
    ],
  },
  {
    path: "/raporlar",
    heading: "Raporlar",
    tabs: [
      { key: "aylik", label: "Aylık Özet", content: ["Gelir Kaynakları"] },
      { key: "harcamalar", label: "Harcamalar", content: ["Harcama Trendi", "Kategori Kırılımı"] },
    ],
  },
  {
    path: "/ayarlar",
    heading: "Ayarlar",
    tabs: [
      { key: "kategoriler", label: "Kategoriler", content: ["Gelir ve gider kategorilerini yönet.", "Yatırım Türleri"] },
      {
        key: "baglantilar",
        label: "Bağlantılar",
        content: ["Bildirim Ayarları", "Yapay Zeka (LLM) Anahtarları", "API Anahtarları", "Son Kullanım"],
      },
    ],
  },
];

export const redirects: RedirectSpec[] = [
  { from: "/portfoy", path: "/varliklarim", tab: "portfoy" },
  { from: "/borclar", path: "/varliklarim", tab: "borclar" },
  { from: "/net-varlik", path: "/varliklarim", tab: "portfoy" },
  { from: "/harcamalar", path: "/raporlar", tab: "harcamalar" },
  { from: "/aylik-genel-bakis", path: "/raporlar", tab: "aylik" },
  { from: "/takvim", path: "/islemler", tab: "takvim" },
  { from: "/islemler/tekrarlayan", path: "/islemler", tab: "tekrarlayan" },
  { from: "/audit-loglar", path: "/ayarlar", tab: "baglantilar" },
  { from: "/ayarlar?tab=bildirimler", path: "/ayarlar", tab: "baglantilar" },
  { from: "/ayarlar?tab=entegrasyonlar", path: "/ayarlar", tab: "baglantilar" },
  { from: "/ayarlar?tab=hesap-gecmisi", path: "/ayarlar", tab: "baglantilar" },
  { from: "/raporlar?tab=net-varlik", path: "/varliklarim", tab: "portfoy" },
  { from: "/bildirimler", path: "/dashboard" },
];
