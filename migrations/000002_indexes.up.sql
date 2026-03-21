CREATE INDEX slots_room_id_start_at_idx ON slots (room_id, start_at);

CREATE UNIQUE INDEX bookings_active_slot_id_uidx
    ON bookings (slot_id)
    WHERE status = 'active';

CREATE INDEX bookings_created_at_id_desc_idx
    ON bookings (created_at DESC, id DESC);

CREATE INDEX bookings_user_id_slot_id_idx
    ON bookings (user_id, slot_id);

CREATE UNIQUE INDEX users_system_role_uidx
    ON users (role)
    WHERE is_system = TRUE;
