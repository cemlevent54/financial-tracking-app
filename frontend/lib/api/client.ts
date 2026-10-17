import { localizeApiError, NETWORK_ERROR_STATUS, type ApiErrorBody } from "../i18n/api-errors";
import type { ErrorCode } from "../i18n/error-codes";
import { getCurrentLocale } from "../i18n/locale";

export const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

/**
 * API hatası. `message` seçili dile çevrilmiştir; dallanma için `code`
 * (backend apperr kataloğu) kullanılır, mesaj metni değil.
 */
export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public code?: ErrorCode | string,
    public module?: string,
    public requestId?: string,
    public details?: Record<string, unknown> | null,
    public rawMessage?: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

function logApiError(err: ApiError, endpoint: string) {
  const log = err.status >= 500 || err.status === NETWORK_ERROR_STATUS ? console.error : console.warn;
  log(
    `[api:${err.module ?? "?"}] ${err.status} ${err.code ?? "no_code"} ${endpoint}` +
      (err.requestId ? ` req=${err.requestId}` : ""),
    err.details ?? "",
    err.rawMessage ?? "",
  );
}

export async function fetchClient(endpoint: string, options: RequestInit = {}) {
  const url = `${API_BASE_URL}/api/v1${endpoint}`;

  const { headers, ...rest } = options;
  const defaultOptions: RequestInit = {
    ...rest,
    headers: {
      "Content-Type": "application/json",
      ...headers,
    },
  };

  let response: Response;
  try {
    response = await fetch(url, defaultOptions);
  } catch {
    const err = new ApiError(localizeApiError(null, NETWORK_ERROR_STATUS, getCurrentLocale()), NETWORK_ERROR_STATUS);
    logApiError(err, endpoint);
    throw err;
  }

  // Ara katmanlar (proxy vb.) JSON dışı gövde dönebilir; o durumda metin mesaj olarak alınır.
  const text = await response.text();
  let data: any = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = null;
  }

  if (!response.ok) {
    const body: ApiErrorBody = data ?? { message: text || undefined };
    const info = body.error ?? undefined;
    const err = new ApiError(
      localizeApiError(body, response.status, getCurrentLocale()),
      response.status,
      info?.code,
      info?.module,
      info?.request_id ?? response.headers.get("X-Request-ID") ?? undefined,
      info?.details,
      body.message,
    );
    logApiError(err, endpoint);
    throw err;
  }

  return data;
}
