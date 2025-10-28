package dbrepo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/vadim-vep/booking/internal/models"
	"golang.org/x/crypto/bcrypt"
)

func (m *postgresDBRepo) AllUsers() bool {
	return true
}

// InsertReservation inserts a reservation into the database
func (m *postgresDBRepo) InsertReservation(res models.Reservation) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var newID int

	statement := `INSERT INTO reservations (first_name, last_name, email, phone, start_date, end_date, 
                          room_id, created_at, updated_at) 
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`

	err := m.DB.QueryRowContext(ctx, statement,
		res.FirstName,
		res.LastName,
		res.Email,
		res.Phone,
		res.StartDate,
		res.EndDate,
		res.RoomID,
		time.Now(),
		time.Now(),
	).Scan(&newID)

	if err != nil {
		return 0, err
	}
	return newID, nil
}

// InsertRoomRestriction inserts a room restriction into the database
func (m *postgresDBRepo) InsertRoomRestriction(r models.RoomRestriction) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	statement := `INSERT INTO room_restrictions (room_id, start_date, end_date, reservation_id, restriction_id,
                               created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := m.DB.ExecContext(ctx, statement,
		r.RoomID,
		r.StartDate,
		r.EndDate,
		r.ReservationID,
		r.RestrictionID,
		time.Now(), //created_at
		time.Now()) //updated_at
	if err != nil {
		return err
	}
	return nil
}

// SearchAvailabilityByDates returns true if availability exists for roomID and false if not
func (m *postgresDBRepo) SearchAvailabilityByDates(start, end time.Time, roomID int) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `SELECT COUNT(id) 
			  FROM room_restrictions 
			  WHERE room_id=$1 AND
			        $2<end_date AND $3>start_date`

	var numRows int

	row := m.DB.QueryRowContext(ctx, query, roomID, start, end)
	err := row.Scan(&numRows)
	if err != nil {
		return false, err
	}
	if numRows == 0 {
		return true, nil
	}
	return false, nil
}

// SearchAvailabilityForAllRooms returns a slice of all rooms that are not reserved for a given time period
func (m *postgresDBRepo) SearchAvailabilityForAllRooms(start, end time.Time) ([]models.Room, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `SELECT r.id, r.room_name
			FROM rooms r
			WHERE r.id NOT IN 
			(SELECT rr.room_id FROM room_restrictions rr WHERE $1<rr.end_date AND $2>rr.start_date)`

	var rooms []models.Room
	rows, err := m.DB.QueryContext(ctx, query, start, end)
	if err != nil {
		return rooms, err
	}

	for rows.Next() {
		var room models.Room
		err := rows.Scan(&room.ID, &room.RoomName)
		if err != nil {
			return rooms, err
		}
		rooms = append(rooms, room)

	}
	fmt.Println("__________________")
	return rooms, nil
}

// GetRoomByID returns a room name by its ID
func (m *postgresDBRepo) GetRoomByID(id int) (models.Room, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var room models.Room
	query := `SELECT r.id, r.room_name, r.created_at, r.updated_at
			FROM rooms r
			WHERE r.id = $1`

	err := m.DB.QueryRowContext(ctx, query, id).Scan(
		&room.ID,
		&room.RoomName,
		&room.CreatedAt,
		&room.UpdatedAt,
	)
	if err != nil {
		return room, err
	}
	return room, nil
}

// GetUserByID returns a user by its ID
func (m *postgresDBRepo) GetUserByID(id int) (models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `SELECT id, first_name, last_name, email, password, access_level, created_at, updated_at
				FROM users WHERE id = $1`

	row := m.DB.QueryRowContext(ctx, query, id)

	var u models.User
	err := row.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Password, &u.AccessLevel, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return u, err
	}
	return u, nil
}

// UpdateUser updates a user's information in the database'
func (m *postgresDBRepo) UpdateUser(u models.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `UPDATE users SET first_name = $1, last_name = $2, email = $3, access_level=$4, updated_at=$5`

	_, err := m.DB.ExecContext(ctx, query,
		u.FirstName,
		u.LastName,
		u.Email,
		u.AccessLevel,
		time.Now(),
	)

	if err != nil {
		return err
	}
	return nil
}

// Authenticate authenticates a user
func (m *postgresDBRepo) Authenticate(email, testPassword string) (int, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var id int
	var hashedPassword string

	query := `SELECT id, password FROM users WHERE email = $1`
	row := m.DB.QueryRowContext(ctx, query, email)
	err := row.Scan(&id, &hashedPassword)
	if err != nil {
		return id, "", err
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(testPassword))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return 0, "", errors.New("incorrect password")
	} else if err != nil {
		return 0, "", err
	}
	return id, hashedPassword, nil
}

// AllReservations returns a slice of all reservations in the database
func (m *postgresDBRepo) AllReservations() ([]models.Reservation, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var reservations []models.Reservation

	query := `SELECT r.id, r.first_name, r.last_name, r.email, r.phone, r.start_date, 
       			r.end_date, r.room_id, r.created_at, r.updated_at, r.processed,
       			rm.id, rm.room_name
				FROM reservations r LEFT JOIN rooms rm ON (r.room_id = rm.id)
				ORDER BY r.start_date ASC`

	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return reservations, err
	}

	defer rows.Close()

	for rows.Next() {
		var i models.Reservation
		err := rows.Scan(&i.ID, &i.FirstName, &i.LastName,
			&i.Email, &i.Phone, &i.StartDate, &i.EndDate,
			&i.RoomID, &i.CreatedAt, &i.UpdatedAt, &i.Processed,
			&i.Room.ID, &i.Room.RoomName)
		if err != nil {
			return reservations, err
		}
		reservations = append(reservations, i)
	}
	if err := rows.Err(); err != nil {
		return reservations, err
	}
	return reservations, nil
}

// AllNewReservations returns a slice of all NEW reservations in the database
func (m *postgresDBRepo) AllNewReservations() ([]models.Reservation, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var reservations []models.Reservation

	query := `SELECT r.id, r.first_name, r.last_name, r.email, r.phone, r.start_date, 
       			r.end_date, r.room_id, r.created_at, r.updated_at,
       			rm.id, rm.room_name
				FROM reservations r LEFT JOIN rooms rm ON (r.room_id = rm.id)
				WHERE processed = 0
				ORDER BY r.start_date ASC`

	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return reservations, err
	}

	defer rows.Close()

	for rows.Next() {
		var i models.Reservation
		err := rows.Scan(&i.ID, &i.FirstName, &i.LastName,
			&i.Email, &i.Phone, &i.StartDate, &i.EndDate,
			&i.RoomID, &i.CreatedAt, &i.UpdatedAt,
			&i.Room.ID, &i.Room.RoomName)
		if err != nil {
			return reservations, err
		}
		reservations = append(reservations, i)
	}
	if err := rows.Err(); err != nil {
		return reservations, err
	}
	return reservations, nil
}
