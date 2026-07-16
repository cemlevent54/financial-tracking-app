-- "Şimdi Hesapla" artık aynı gün için üzerine yazmalı (upsert), önceki
-- davranış her tıklamada yeni satır ekliyordu. Önce var olan aynı-gün
-- kopyalarını (varsa) en güncel olan hariç temizle, sonra tekilliği zorunlu kıl.
DELETE FROM net_worth_snapshots a
USING net_worth_snapshots b
WHERE a.user_id = b.user_id
  AND a.snapshot_date = b.snapshot_date
  AND a.created_at < b.created_at;

ALTER TABLE net_worth_snapshots
    ADD CONSTRAINT net_worth_snapshots_user_id_snapshot_date_key UNIQUE (user_id, snapshot_date);
