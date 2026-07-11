// Dashboard için örnek (mock) veri — backend'de transactions/investments
// endpoint'leri gelene kadar geçici. Gerçek veriyle değiştirilecek.

export const netWorthSeries = [
  { month: "Şub", value: 412000 },
  { month: "Mar", value: 428500 },
  { month: "Nis", value: 421000 },
  { month: "May", value: 455000 },
  { month: "Haz", value: 478200 },
  { month: "Tem", value: 512400 },
];

export const categoryBreakdown = [
  { name: "Kira", value: 18500, color: "hsl(var(--expense))" },
  { name: "Market", value: 9200, color: "hsl(var(--subscription))" },
  { name: "Ulaşım", value: 3400, color: "hsl(var(--debt))" },
  { name: "Abonelik", value: 1250, color: "hsl(var(--invest-fund))" },
  { name: "Diğer", value: 4600, color: "hsl(var(--muted-foreground))" },
];

export type Txn = {
  id: string;
  title: string;
  category: string;
  date: string;
  amount: number;
  type: "income" | "expense";
};

export const recentTxns: Txn[] = [
  { id: "1", title: "Maaş", category: "Gelir", date: "1 Tem", amount: 62000, type: "income" },
  { id: "2", title: "Ev kirası", category: "Kira", date: "3 Tem", amount: -18500, type: "expense" },
  { id: "3", title: "Migros", category: "Market", date: "5 Tem", amount: -1840, type: "expense" },
  { id: "4", title: "Freelance proje", category: "Gelir", date: "8 Tem", amount: 14500, type: "income" },
  { id: "5", title: "Spotify + Netflix", category: "Abonelik", date: "9 Tem", amount: -350, type: "expense" },
];

export const summary = {
  netWorth: 512400,
  income: 76500,
  expense: 34950,
  cardDebt: 21400,
};
