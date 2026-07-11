import "./globals.css";

export const metadata = {
  title: "Finans App",
  description: "Kişisel finans yönetim uygulaması",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="tr">
      <body>{children}</body>
    </html>
  );
}
