import { CategoryManager } from "@/components/settings/category-manager";
import { AccountManager } from "@/components/settings/account-manager";
import { ApiKeyManager } from "@/components/settings/api-key-manager";
import { NotificationSettings } from "@/components/settings/notification-settings";

export default function AyarlarPage() {
  return (
    <div className="mx-auto max-w-4xl space-y-6">
      <div>
        <h2 className="font-display text-2xl font-semibold tracking-tight">Ayarlar</h2>
        <p className="text-sm text-muted-foreground">
          Hesap ve uygulama tercihlerini yönet.
        </p>
      </div>
      <CategoryManager />
      <AccountManager />
      <NotificationSettings />
      <ApiKeyManager />
    </div>
  );
}
