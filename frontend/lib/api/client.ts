export const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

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

  const response = await fetch(url, defaultOptions);
  
  // API response body parsing
  const data = await response.json();

  if (!response.ok) {
    throw new Error(data.message || "Bir hata oluştu");
  }

  return data;
}
