-- Hiçbir yerde kullanılmayan kolonlar: bildirimler yalnızca uygulama içi,
-- hesap tipi ise hiçbir hesaplamayı etkilemiyordu.
ALTER TABLE notifications
    DROP COLUMN channel,
    DROP COLUMN scheduled_for,
    DROP COLUMN sent_at;

ALTER TABLE accounts DROP COLUMN account_type;
