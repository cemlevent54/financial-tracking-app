import type { APIRequestContext } from "@playwright/test";
import { API_URL, EMAIL, PASSWORD } from "./env";

/** `/api/v1` altına JSON isteği atar; 2xx dışı yanıtta gövdeyle birlikte hata verir. */
export async function callApi<T = any>(
  request: APIRequestContext,
  method: "GET" | "POST" | "PUT" | "PATCH" | "DELETE",
  path: string,
  token?: string,
  data?: unknown,
): Promise<T> {
  const res = await request.fetch(`${API_URL}/api/v1${path}`, {
    method,
    headers: token ? { Authorization: `Bearer ${token}` } : {},
    data,
  });
  const text = await res.text();
  if (!res.ok()) throw new Error(`${method} ${path} → ${res.status()} ${text}`);
  return text ? JSON.parse(text).data : (undefined as T);
}

const day = (offset: number) => new Date(Date.now() + offset * 86_400_000).toISOString().slice(0, 10);

/**
 * Test kullanıcısını kaydeder ve her sayfayı dolduracak en az veriyi girer.
 * Yalnızca kullanıcı yokken çağrılır; var olan kullanıcının verisine dokunulmaz.
 */
export async function createUserWithData(request: APIRequestContext) {
  await callApi(request, "POST", "/auth/register", undefined, { email: EMAIL, password: PASSWORD, name: "Demo" });
  const { access_token: token } = await callApi(request, "POST", "/auth/login", undefined, {
    email: EMAIL,
    password: PASSWORD,
  });
  const post = (path: string, data: unknown) => callApi(request, "POST", path, token, data);

  await post("/exchange-rates", { currency_pair: "USDTRY", rate: 41.25, effective_date: day(0) });

  const salary = await post("/categories", { name: "Maaş", type: "income", color_hex: "#22C55E" });
  const market = await post("/categories", { name: "Market", type: "expense", color_hex: "#EF4444" });

  const account = await post("/accounts", { name: "Vadesiz TRY", currency: "TRY" });
  await post(`/accounts/${account.id}/balances`, { balance: 48250.75, currency: "TRY", balance_date: day(-20) });

  const transaction = { account_id: account.id, currency: "TRY", status: "paid" };
  await post("/transactions", {
    ...transaction, type: "income", category_id: salary.id, amount: 62400, transaction_date: day(-3), note: "Maaş",
  });
  await post("/transactions", {
    ...transaction, type: "expense", category_id: market.id, amount: 1284.35, transaction_date: day(-1), note: "Haftalık market",
  });

  // symbol_code yok: değer elle girilir, dış fiyat servisi gerekmez.
  const type = await post("/investment-types", { name: "Hisse", color_hex: "#3B82F6", pricing_class: "hisse" });
  const investment = await post("/investments", { investment_type_id: type.id, name: "Örnek Hisse", currency: "TRY" });
  await post(`/investments/${investment.id}/values`, { value: 31870.4, value_date: day(-1) });

  await post("/net-worth-snapshots", {});
}
