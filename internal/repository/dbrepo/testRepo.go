package dbrepo

import (
	"errors"
	"time"

	"github.com/vadim-vep/booking/internal/models"
)

func (m *testPostgresRepo) AllUsers() bool {
	return true
}

// InsertReservation inserts a reservation into the database
func (m *testPostgresRepo) InsertReservation(res models.Reservation) (int, error) {
	return 1, nil
}

// InsertRoomRestriction inserts a room restriction into the database
func (m *testPostgresRepo) InsertRoomRestriction(r models.RoomRestriction) error {
	return nil
}

// SearchAvailabilityByDates returns true if availability exists for roomID and false if not
func (m *testPostgresRepo) SearchAvailabilityByDates(start, end time.Time, roomID int) (bool, error) {
	return false, nil
}

// SearchAvailabilityForAllRooms returns a slice of all rooms that are not reserved for a given time period
func (m *testPostgresRepo) SearchAvailabilityForAllRooms(start, end time.Time) ([]models.Room, error) {

	var rooms []models.Room
	return rooms, nil
}

// GetRoomByID returns a room name by its ID
func (m *testPostgresRepo) GetRoomByID(id int) (models.Room, error) {
	var room models.Room
	if id > 2 {
		return room, errors.New("room not found")
	}
	return room, nil
}

func (m *testPostgresRepo) GetUserByID(id int) (models.User, error) {
	var u models.User
	return u, nil
}

func (m *testPostgresRepo) UpdateUser(u models.User) error {
	return nil
}

func (m *testPostgresRepo) Authenticate(email, testPassword string) (int, string, error) {
	return 1, "", nil
}

func (m *testPostgresRepo) AllReservations() ([]models.Reservation, error) {
	var reservations []models.Reservation
	return reservations, nil
}

func (m *testPostgresRepo) AllNewReservations() ([]models.Reservation, error) {
	var reservations []models.Reservation
	return reservations, nil
}

func (m *testPostgresRepo) GetReservationByID(id int) (models.Reservation, error) {
	var res models.Reservation
	return res, nil
}

func (m *testPostgresRepo) UpdateReservation(u models.Reservation) error {
	return nil
}

func (m *testPostgresRepo) DeleteReservation(id int) error {
	return nil
}

func (m *testPostgresRepo) UpdateProcessedForReservation(id, processed int) error {
	return nil
}

func (m *testPostgresRepo) AllRooms() ([]models.Room, error) {
	var rooms []models.Room
	return rooms, nil
}

// GetRestrictionsForRoomByDate returns a slice of all room restrictions for a given room ID and date range
func (m *testPostgresRepo) GetRestrictionsForRoomByDate(roomID int, start, end time.Time) ([]models.RoomRestriction, error) {
	var restrictions []models.RoomRestriction
	return restrictions, nil
}

// InsertBlockForRoom inserts a block of time (restriction) for a given room ID
func (m *testPostgresRepo) InsertBlockForRoom(id int, startDate time.Time) error {
	return nil

}

// DeleteBlockByID deletes a block of time (restriction) for a given room ID
func (m *testPostgresRepo) DeleteBlockByID(id int) error {
	return nil

}
