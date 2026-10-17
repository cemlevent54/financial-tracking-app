import type { Locale } from "./locale";
import { errorCatalog, fieldLabels, type ErrorCode } from "./error-codes.ts";

// API hata yanıtlarını seçili dile çevirir. Metinler backend kataloğundan
// (backend/internal/apperr → `make errcodes` → error-codes.ts) gelir; burada
// yalnızca {ayrıntı} doldurma ve kodsuz yanıtlar için durum koduna göre yedek var.
// Saf fonksiyonlar — npm test ile test edilir.

/** Ağ hatası (sunucuya ulaşılamadı) için kullanılan durum kodu. */
export const NETWORK_ERROR_STATUS = 0;

/** Backend hata gövdesindeki `error` alanı. */
export interface ApiErrorInfo {
  code?: string;
  module?: string;
  request_id?: string;
  details?: Record<string, unknown> | null;
}

export interface ApiErrorBody {
  message?: string;
  error?: ApiErrorInfo | null;
}

const networkError: Record<Locale, string> = {
  tr: "Sunucuya ulaşılamadı. İnternet bağlantını kontrol edip tekrar dene.",
  en: "Couldn't reach the server. Check your connection and try again.",
};

// backend apperr.ByStatus ile aynı eşleme: kodsuz yanıtlar (ör. proxy) için.
function codeForStatus(status: number): ErrorCode {
  switch (status) {
    case 400: return "common.bad_request";
    case 401: return "common.unauthorized";
    case 403: return "common.forbidden";
    case 404: return "common.not_found";
    case 409: return "common.conflict";
    case 429: return "common.rate_limited";
    case 502: return "common.upstream_error";
    case 503: return "common.unavailable";
  }
  return status >= 500 ? "common.internal" : "common.bad_request";
}

export function isErrorCode(code: unknown): code is ErrorCode {
  return typeof code === "string" && Object.prototype.hasOwnProperty.call(errorCatalog, code);
}

function render(template: string, details: Record<string, unknown> | null | undefined, locale: Locale) {
  const text = template.replace(/\{(\w+)\}/g, (_, key: string) => {
    const value = details?.[key];
    if (value == null) return key;
    if (key === "field") return fieldLabels[String(value)]?.[locale] ?? String(value);
    return String(value);
  });
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/** 5xx yanıtlarında kullanıcının bildirebilmesi için istek kimliği eklenir. */
function withRef(text: string, status: number, requestId?: string) {
  if (status < 500 || status === 502 || !requestId) return text;
  return `${text} (Ref: ${requestId})`;
}

export function localizeApiError(body: ApiErrorBody | null | undefined, status: number, locale: Locale): string {
  if (status === NETWORK_ERROR_STATUS) return networkError[locale];

  const info = body?.error;
  if (isErrorCode(info?.code)) {
    const text = render(errorCatalog[info.code][locale], info.details, locale);
    return withRef(text, status, info.request_id);
  }

  // Kodsuz yanıt: 4xx'te backend mesajı İngilizce arayüzde aynen, Türkçede genel mesajla gösterilir.
  const fallback = errorCatalog[codeForStatus(status)][locale];
  const raw = body?.message?.trim();
  if (!raw || status >= 500) return withRef(fallback, status, info?.request_id);
  return locale === "en" ? raw : `${fallback.replace(/\.$/, "")}: ${raw}`;
}
