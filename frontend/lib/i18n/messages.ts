import type { Locale } from "./locale";

// Arayüz metinleri. Anahtar eklerken iki dili birlikte doldur; `tr` kaynak sözlüktür.
const tr = {
  "common.loading": "Yükleniyor…",

  "language.label": "Dil",
  "language.tr": "Türkçe",
  "language.en": "English",

  "nav.dashboard": "Panel",
  "nav.transactions": "İşlemler",
  "nav.assets": "Varlıklarım",
  "nav.reports": "Raporlar",
  "nav.settings": "Ayarlar",
  "nav.main": "Ana menü",

  "user.guest": "Misafir",
  "user.notSignedIn": "Giriş yapılmadı",
  "user.account": "Hesabım",
  "user.lightTheme": "Açık tema",
  "user.darkTheme": "Koyu tema",
  "user.logout": "Çıkış yap",

  "auth.tagline": "Paranın tamamı, tek bir sakin ekranda.",
  "auth.point1": "Gelir, gider, kredi kartı ve yatırım tek panelde",
  "auth.point2": "Her kayıt tarih damgalı — geçmişin hep korunur",
  "auth.point3": "Net varlığın zaman içinde nasıl büyüdüğünü gör",
  "auth.email": "E-posta",
  "auth.emailPlaceholder": "ornek@eposta.com",
  "auth.password": "Parola",
  "auth.name": "Ad Soyad",
  "auth.namePlaceholder": "Adın Soyadın",

  "login.title": "Tekrar hoş geldin",
  "login.subtitle": "Hesabına giriş yaparak devam et.",
  "login.submit": "Giriş yap",
  "login.success": "Giriş yapıldı",
  "login.failed": "Giriş başarısız",
  "login.noToken": "Erişim jetonu alınamadı",
  "login.noAccount": "Hesabın yok mu?",
  "login.toRegister": "Kayıt ol",
  "login.demo": "Demo hesabıyla dene",
  "login.demoHint": "Örnek verilerle dolu bir hesap; kayıt gerekmez.",

  "register.title": "Hesabını oluştur",
  "register.subtitle": "Birkaç saniye, sonra panelin hazır.",
  "register.passwordPlaceholder": "En az 8 karakter",
  "register.submit": "Kayıt ol",
  "register.success": "Hesap oluşturuldu, giriş yapabilirsin",
  "register.failed": "Kayıt başarısız",
  "register.haveAccount": "Zaten hesabın var mı?",
  "register.toLogin": "Giriş yap",
} as const;

export type MessageKey = keyof typeof tr;

const en: Record<MessageKey, string> = {
  "common.loading": "Loading…",

  "language.label": "Language",
  "language.tr": "Türkçe",
  "language.en": "English",

  "nav.dashboard": "Dashboard",
  "nav.transactions": "Transactions",
  "nav.assets": "My Assets",
  "nav.reports": "Reports",
  "nav.settings": "Settings",
  "nav.main": "Main menu",

  "user.guest": "Guest",
  "user.notSignedIn": "Not signed in",
  "user.account": "My account",
  "user.lightTheme": "Light theme",
  "user.darkTheme": "Dark theme",
  "user.logout": "Sign out",

  "auth.tagline": "All your money, on one calm screen.",
  "auth.point1": "Income, expenses, credit cards and investments in one panel",
  "auth.point2": "Every record is time-stamped — your history is always kept",
  "auth.point3": "See how your net worth grows over time",
  "auth.email": "Email",
  "auth.emailPlaceholder": "you@example.com",
  "auth.password": "Password",
  "auth.name": "Full name",
  "auth.namePlaceholder": "Your full name",

  "login.title": "Welcome back",
  "login.subtitle": "Sign in to your account to continue.",
  "login.submit": "Sign in",
  "login.success": "Signed in",
  "login.failed": "Sign-in failed",
  "login.noToken": "Couldn't get an access token",
  "login.noAccount": "Don't have an account?",
  "login.toRegister": "Sign up",
  "login.demo": "Try the demo account",
  "login.demoHint": "An account filled with sample data; no sign-up needed.",

  "register.title": "Create your account",
  "register.subtitle": "A few seconds, then your dashboard is ready.",
  "register.passwordPlaceholder": "At least 8 characters",
  "register.submit": "Sign up",
  "register.success": "Account created, you can sign in now",
  "register.failed": "Sign-up failed",
  "register.haveAccount": "Already have an account?",
  "register.toLogin": "Sign in",
};

export const messages: Record<Locale, Record<MessageKey, string>> = { tr, en };
