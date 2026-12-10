package main

import (
	"errors"
	"fmt"
	"sync"
)

const (
	active   = "active"
	deleting = "deleting"
)

var errDeleting = errors.New("file is being deleted")

// Each file models one PostgreSQL row locked by both ownership operations.
type file struct {
	mu     sync.Mutex
	status string
	owners map[int]struct{}
}

func newFile(owner int) *file {
	return &file{status: active, owners: map[int]struct{}{owner: {}}}
}

func (f *file) addOwner(owner int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.status == deleting {
		return errDeleting
	}
	f.owners[owner] = struct{}{}
	return nil
}

// removeOwner returns true only for the transition that schedules object deletion.
func (f *file) removeOwner(owner int) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.owners[owner]; !exists {
		return false
	}
	delete(f.owners, owner)
	if len(f.owners) != 0 {
		return false
	}
	f.status = deleting
	return true
}

func main() {
	f := newFile(1)
	fmt.Println("last owner removed, schedule deletion:", f.removeOwner(1))
	fmt.Println("add owner after removal:", f.addOwner(2))

	shared := newFile(1)
	if err := shared.addOwner(2); err != nil {
		panic(err)
	}
	fmt.Println("another owner present, schedule deletion:", shared.removeOwner(1))
}
