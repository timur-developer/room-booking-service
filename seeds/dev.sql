SET TIME ZONE 'UTC';

BEGIN;

DELETE FROM bookings
WHERE slot_id IN (
    SELECT id
    FROM slots
    WHERE room_id IN (
        '10000000-0000-0000-0000-000000000001',
        '10000000-0000-0000-0000-000000000002'
    )
);

DELETE FROM slots
WHERE room_id IN (
    '10000000-0000-0000-0000-000000000001',
    '10000000-0000-0000-0000-000000000002'
);

DELETE FROM room_schedules
WHERE id IN (
    '10000000-0000-0000-0000-000000000011',
    '10000000-0000-0000-0000-000000000012'
);

DELETE FROM rooms
WHERE id IN (
    '10000000-0000-0000-0000-000000000001',
    '10000000-0000-0000-0000-000000000002'
);

INSERT INTO rooms (id, name, description, capacity, created_at)
VALUES
    (
        '10000000-0000-0000-0000-000000000001',
        'Seed Atlas',
        'Seeded room for local development',
        6,
        NOW()
    ),
    (
        '10000000-0000-0000-0000-000000000002',
        'Seed Focus',
        'Secondary seeded room for local development',
        4,
        NOW()
    );

INSERT INTO room_schedules (id, room_id, days_of_week, start_time, end_time, created_at)
VALUES
    (
        '10000000-0000-0000-0000-000000000011',
        '10000000-0000-0000-0000-000000000001',
        ARRAY[1, 2, 3, 4, 5, 6, 7]::SMALLINT[],
        '09:00',
        '12:00',
        NOW()
    ),
    (
        '10000000-0000-0000-0000-000000000012',
        '10000000-0000-0000-0000-000000000002',
        ARRAY[1, 2, 3, 4, 5, 6, 7]::SMALLINT[],
        '13:00',
        '15:00',
        NOW()
    );

WITH seed_clock AS (
    SELECT date_trunc('hour', NOW()) + INTERVAL '2 hours' AS base_start
),
seed_slots AS (
    SELECT *
    FROM (
        VALUES
            ('10000000-0000-0000-0000-000000000101'::UUID, '10000000-0000-0000-0000-000000000001'::UUID, '10000000-0000-0000-0000-000000000011'::UUID, 0),
            ('10000000-0000-0000-0000-000000000102'::UUID, '10000000-0000-0000-0000-000000000001'::UUID, '10000000-0000-0000-0000-000000000011'::UUID, 30),
            ('10000000-0000-0000-0000-000000000103'::UUID, '10000000-0000-0000-0000-000000000001'::UUID, '10000000-0000-0000-0000-000000000011'::UUID, 60),
            ('10000000-0000-0000-0000-000000000104'::UUID, '10000000-0000-0000-0000-000000000002'::UUID, '10000000-0000-0000-0000-000000000012'::UUID, 1440),
            ('10000000-0000-0000-0000-000000000105'::UUID, '10000000-0000-0000-0000-000000000002'::UUID, '10000000-0000-0000-0000-000000000012'::UUID, 1470),
            ('10000000-0000-0000-0000-000000000106'::UUID, '10000000-0000-0000-0000-000000000002'::UUID, '10000000-0000-0000-0000-000000000012'::UUID, 1500)
    ) AS values_table(id, room_id, schedule_id, offset_minutes)
)
INSERT INTO slots (id, room_id, schedule_id, start_at, end_at, created_at)
SELECT
    seed_slots.id,
    seed_slots.room_id,
    seed_slots.schedule_id,
    seed_clock.base_start + (seed_slots.offset_minutes * INTERVAL '1 minute'),
    seed_clock.base_start + ((seed_slots.offset_minutes + 30) * INTERVAL '1 minute'),
    NOW()
FROM seed_slots
CROSS JOIN seed_clock;

INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at, cancelled_at)
VALUES
    (
        '10000000-0000-0000-0000-000000000201',
        '10000000-0000-0000-0000-000000000104',
        '00000000-0000-0000-0000-000000000002',
        'active',
        'https://conference.test/seed-room-focus',
        NOW(),
        NULL
    ),
    (
        '10000000-0000-0000-0000-000000000202',
        '10000000-0000-0000-0000-000000000102',
        '00000000-0000-0000-0000-000000000002',
        'cancelled',
        NULL,
        NOW(),
        NOW()
    );

COMMIT;
