-- Transfer yönü: 'out' = kasadan çıkış (ör. yatırım alışı), 'in' = kasaya
-- giriş (ör. yatırım satışı). Sadece type='transfer' kayıtlarında anlamlıdır;
-- mevcut transfer kayıtları kasadan çıkış olarak davrandığı için varsayılan 'out'.
ALTER TABLE transactions
    ADD COLUMN transfer_direction TEXT NOT NULL DEFAULT 'out'
    CHECK (transfer_direction IN ('in','out'));
