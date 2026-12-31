package interfaces

import (
	"errors"
	"testing"
)

func TestMemoryStoreFind(t *testing.T) {
	user := User{ID: 7, Name: "小林"}
	store := &MemoryStore{Users: map[int]User{7: user}}
	if got, err := store.Find(7); got != user || err != nil {
		t.Errorf("Find(7) = (%v, %v), want (%v, nil)", got, err, user)
	}

	for _, store := range []*MemoryStore{store, {Users: map[int]User{}}, {}} {
		if got, err := store.Find(8); got != (User{}) || err != ErrUserNotFound {
			t.Errorf("Find(8) with %v = (%v, %v), want (User{}, ErrUserNotFound)", store.Users, got, err)
		}
	}
}

type testStore struct {
	user  User
	err   error
	calls []int
}

func (s *testStore) Find(id int) (User, error) {
	s.calls = append(s.calls, id)
	return s.user, s.err
}

func TestUserServiceName(t *testing.T) {
	offline := errors.New("store unavailable")
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"found", nil, "小林"},
		{"missing", ErrUserNotFound, ""},
		{"offline", offline, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &testStore{user: User{ID: 7, Name: "小林"}, err: tc.err}
			service := UserService{Store: store}
			got, err := service.Name(7)
			if got != tc.want || err != tc.err {
				t.Errorf("Name(7) = (%q, %v), want (%q, %v)", got, err, tc.want, tc.err)
			}
			if len(store.calls) != 1 || store.calls[0] != 7 {
				t.Errorf("Find calls = %v, want [7]", store.calls)
			}
		})
	}
}
