-- name: GetUserByRole :one
SELECT id, email, role FROM users WHERE role = $1 LIMIT 1;

-- name: CreateRoom :one
INSERT INTO rooms (name, description, capacity) 
VALUES ($1, $2, $3) 
RETURNING *;

-- name: ListRooms :many
SELECT * FROM rooms ORDER BY created_at DESC;

-- name: GetRoomByID :one
SELECT * FROM rooms WHERE id = $1 LIMIT 1;

-- name: CreateSchedule :one
INSERT INTO schedules (room_id, days_of_week, start_time, end_time) 
VALUES ($1, $2, $3, $4) 
RETURNING *;

-- name: CheckScheduleExists :one
SELECT EXISTS(SELECT 1 FROM schedules WHERE room_id = $1);

-- name: ListAllSchedules :many
SELECT * FROM schedules;

-- name: CreateSlot :one
INSERT INTO slots (room_id, start_time, end_time) 
VALUES ($1, $2, $3) 
ON CONFLICT (room_id, start_time) DO NOTHING 
RETURNING *;

-- name: ListAvailableSlots :many
SELECT s.* 
FROM slots s
LEFT JOIN bookings b ON s.id = b.slot_id AND b.status = 'active'
WHERE s.room_id = $1 
  AND s.start_time >= $2 
  AND s.start_time < $3 
  AND b.id IS NULL
ORDER BY s.start_time ASC;

-- name: CreateBooking :one
INSERT INTO bookings (slot_id, user_id, conference_link) 
VALUES ($1, $2, $3) 
RETURNING *;

-- name: GetBookingByID :one
SELECT * FROM bookings WHERE id = $1 LIMIT 1;

-- name: CancelBooking :one
UPDATE bookings 
SET status = 'cancelled' 
WHERE id = $1 AND user_id = $2 
RETURNING *;

-- name: ListBookings :many
SELECT * FROM bookings 
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountBookings :one
SELECT count(*) FROM bookings;

-- name: ListUserFutureBookings :many
SELECT b.* 
FROM bookings b
JOIN slots s ON b.slot_id = s.id
WHERE b.user_id = $1 
  AND s.start_time > NOW()
ORDER BY s.start_time ASC;

-- name: GetSlotByID :one
SELECT * FROM slots WHERE id = $1 LIMIT 1;