package main

import (
	"errors"
	"testing"
	"TUGAS_CRUD/app/model"
)

// -----------------------------
// Mock: ALUMNI (reuses model.Alumni you provided)
// -----------------------------
type mockAlumniRepo struct {
	data map[int]model.Alumni
}

func newMockAlumni() *mockAlumniRepo {
	return &mockAlumniRepo{
		data: map[int]model.Alumni{
			1: {ID: 1, Nama: "Budi", Email: "budi@mail.com"},
		},
	}
}

func (m *mockAlumniRepo) GetAllAlumni() ([]model.Alumni, error) {
	out := []model.Alumni{}
	for _, v := range m.data {
		out = append(out, v)
	}
	return out, nil
}

func (m *mockAlumniRepo) GetAlumniByID(id int) (model.Alumni, error) {
	if v, ok := m.data[id]; ok {
		return v, nil
	}
	return model.Alumni{}, errors.New("not found")
}

func (m *mockAlumniRepo) CreateAlumni(a *model.Alumni) error {
	newID := len(m.data) + 1
	a.ID = newID
	m.data[newID] = *a
	return nil
}

func (m *mockAlumniRepo) UpdateAlumni(id int, a *model.Alumni) error {
	if _, ok := m.data[id]; !ok {
		return errors.New("not found")
	}
	a.ID = id
	m.data[id] = *a
	return nil
}

func (m *mockAlumniRepo) DeleteAlumni(id int) error {
	if _, ok := m.data[id]; !ok {
		return errors.New("not found")
	}
	delete(m.data, id)
	return nil
}

// -----------------------------
// Mock: USER (test-local struct)
// -----------------------------
type User struct {
	ID       int
	Username string
	Password string
	Role     string
}

type mockUserRepo struct {
	data map[int]User
}

func newMockUser() *mockUserRepo {
	return &mockUserRepo{
		data: map[int]User{
			1: {ID: 1, Username: "admin", Password: "hash", Role: "admin"},
		},
	}
}

func (m *mockUserRepo) GetAllUsers() ([]User, error) {
	out := []User{}
	for _, v := range m.data {
		out = append(out, v)
	}
	return out, nil
}

func (m *mockUserRepo) GetUserByID(id int) (User, error) {
	if v, ok := m.data[id]; ok {
		return v, nil
	}
	return User{}, errors.New("not found")
}

func (m *mockUserRepo) CreateUser(u *User) error {
	newID := len(m.data) + 1
	u.ID = newID
	m.data[newID] = *u
	return nil
}

func (m *mockUserRepo) UpdateUser(id int, u *User) error {
	if _, ok := m.data[id]; !ok {
		return errors.New("not found")
	}
	u.ID = id
	m.data[id] = *u
	return nil
}

func (m *mockUserRepo) DeleteUser(id int) error {
	if _, ok := m.data[id]; !ok {
		return errors.New("not found")
	}
	delete(m.data, id)
	return nil
}

// -----------------------------
// Mock: PEKERJAAN (Mongo-like, use string ID)
// -----------------------------
type Pekerjaan struct {
	ID       string
	AlumniID string
	Title    string
}

type mockPekerjaanRepo struct {
	data map[string]Pekerjaan
	next int
}

func newMockPekerjaan() *mockPekerjaanRepo {
	return &mockPekerjaanRepo{
		data: map[string]Pekerjaan{
			"p1": {ID: "p1", AlumniID: "1", Title: "Dev"},
		},
		next: 2,
	}
}

func (m *mockPekerjaanRepo) GetAllPekerjaan() ([]Pekerjaan, error) {
	out := []Pekerjaan{}
	for _, v := range m.data {
		out = append(out, v)
	}
	return out, nil
}

func (m *mockPekerjaanRepo) GetPekerjaanByID(id string) (Pekerjaan, error) {
	if v, ok := m.data[id]; ok {
		return v, nil
	}
	return Pekerjaan{}, errors.New("not found")
}

func (m *mockPekerjaanRepo) CreatePekerjaan(p *Pekerjaan) error {
	newID := "p" + string(rune(m.next+'0')) // simple deterministic id
	m.next++
	p.ID = newID
	m.data[newID] = *p
	return nil
}

func (m *mockPekerjaanRepo) UpdatePekerjaan(id string, p *Pekerjaan) error {
	if _, ok := m.data[id]; !ok {
		return errors.New("not found")
	}
	p.ID = id
	m.data[id] = *p
	return nil
}

func (m *mockPekerjaanRepo) DeletePekerjaan(id string) error {
	if _, ok := m.data[id]; !ok {
		return errors.New("not found")
	}
	delete(m.data, id)
	return nil
}

// -----------------------------
// Tests: All in one file, AAA + subtests
// -----------------------------

func TestAlumniCRUD(t *testing.T) {
	mock := newMockAlumni()

	t.Run("Alumni_Create", func(t *testing.T) {
		// Arrange
		req := model.Alumni{Nama: "Siti", Email: "siti@mail.com"}
		// Act
		err := mock.CreateAlumni(&req)
		// Assert
		if err != nil {
			t.Fatalf("CreateAlumni error: %v", err)
		}
		if req.ID == 0 {
			t.Fatalf("expected non-zero ID after create")
		}
	})

	t.Run("Alumni_GetAll", func(t *testing.T) {
		// Act
		list, err := mock.GetAllAlumni()
		// Assert
		if err != nil {
			t.Fatalf("GetAllAlumni error: %v", err)
		}
		if len(list) == 0 {
			t.Fatalf("expected at least one alumni")
		}
	})

	t.Run("Alumni_GetByID_Table", func(t *testing.T) {
		cases := []struct {
			name string
			id   int
			want bool
		}{
			{"exists", 1, true},
			{"non-exist", 999, false},
		}
		for _, tc := range cases {
			tc := tc
			t.Run(tc.name, func(t *testing.T) {
				_, err := mock.GetAlumniByID(tc.id)
				if tc.want && err != nil {
					t.Fatalf("expected found id=%d but got error %v", tc.id, err)
				}
				if !tc.want && err == nil {
					t.Fatalf("expected not found id=%d but got nil error", tc.id)
				}
			})
		}
	})

	t.Run("Alumni_Update_Delete", func(t *testing.T) {
		// Arrange
		update := model.Alumni{Nama: "UpdatedName", Email: "new@mail.com"}
		// Act
		err := mock.UpdateAlumni(1, &update)
		if err != nil {
			t.Fatalf("UpdateAlumni error: %v", err)
		}
		got, _ := mock.GetAlumniByID(1)
		if got.Nama != "UpdatedName" {
			t.Fatalf("update did not persist; got name=%s", got.Nama)
		}

		// Delete
		if err := mock.DeleteAlumni(1); err != nil {
			t.Fatalf("DeleteAlumni error: %v", err)
		}
		_, err = mock.GetAlumniByID(1)
		if err == nil {
			t.Fatalf("expected not found after delete")
		}
	})
}

func TestUserCRUD(t *testing.T) {
	mock := newMockUser()

	t.Run("User_Create_GetAll", func(t *testing.T) {
		// Arrange
		req := User{Username: "user1", Password: "pw"}
		// Act
		if err := mock.CreateUser(&req); err != nil {
			t.Fatalf("CreateUser error: %v", err)
		}
		list, err := mock.GetAllUsers()
		// Assert
		if err != nil {
			t.Fatalf("GetAllUsers error: %v", err)
		}
		if len(list) < 1 {
			t.Fatalf("expected at least one user")
		}
	})

	t.Run("User_GetByID_Update_Delete", func(t *testing.T) {
		// Arrange
		req := User{Username: "toUpdate", Password: "pw"}
		_ = mock.CreateUser(&req)
		// Act
		u, err := mock.GetUserByID(req.ID)
		if err != nil {
			t.Fatalf("GetUserByID error: %v", err)
		}
		if u.Username != "toUpdate" {
			t.Fatalf("unexpected username: %s", u.Username)
		}
		// Update
		newU := User{Username: "updated", Password: "pw2"}
		if err := mock.UpdateUser(u.ID, &newU); err != nil {
			t.Fatalf("UpdateUser error: %v", err)
		}
		// Delete
		if err := mock.DeleteUser(u.ID); err != nil {
			t.Fatalf("DeleteUser error: %v", err)
		}
		_, err = mock.GetUserByID(u.ID)
		if err == nil {
			t.Fatalf("expected user gone after delete")
		}
	})
}

func TestPekerjaanCRUD(t *testing.T) {
	mock := newMockPekerjaan()

	t.Run("Pekerjaan_Create_GetAll", func(t *testing.T) {
		// Arrange
		req := Pekerjaan{AlumniID: "1", Title: "Tester"}
		// Act
		if err := mock.CreatePekerjaan(&req); err != nil {
			t.Fatalf("CreatePekerjaan error: %v", err)
		}
		list, err := mock.GetAllPekerjaan()
		// Assert
		if err != nil {
			t.Fatalf("GetAllPekerjaan error: %v", err)
		}
		if len(list) < 1 {
			t.Fatalf("expected at least one pekerjaan")
		}
	})

	t.Run("Pekerjaan_GetByID_Update_Delete", func(t *testing.T) {
		// Arrange
		req := Pekerjaan{AlumniID: "2", Title: "Engineer"}
		_ = mock.CreatePekerjaan(&req)
		// Act: find created id by scanning map
		var createdID string
		for k := range mock.data {
			createdID = k
		}
		got, err := mock.GetPekerjaanByID(createdID)
		if err != nil {
			t.Fatalf("GetPekerjaanByID error: %v", err)
		}
		if got.Title == "" {
			t.Fatalf("expected title set")
		}
		// Update
		newP := Pekerjaan{AlumniID: got.AlumniID, Title: "Lead"}
		if err := mock.UpdatePekerjaan(got.ID, &newP); err != nil {
			t.Fatalf("UpdatePekerjaan error: %v", err)
		}
		// Delete
		if err := mock.DeletePekerjaan(got.ID); err != nil {
			t.Fatalf("DeletePekerjaan error: %v", err)
		}
		_, err = mock.GetPekerjaanByID(got.ID)
		if err == nil {
			t.Fatalf("expected pekerjaan gone after delete")
		}
	})
}
