package main

import "testing"

func TestRemoveLastOwner(t *testing.T) {
	f := newFile(1)
	if f.removeOwner(99) || !f.removeOwner(1) || f.removeOwner(1) {
		t.Fatal("only removing the last existing owner should schedule deletion")
	}
	if err := f.addOwner(2); err != errDeleting {
		t.Fatalf("add owner after last removal: got %v, want %v", err, errDeleting)
	}
	if f.status != deleting || len(f.owners) != 0 {
		t.Fatalf("got status %q, owners %v", f.status, f.owners)
	}
}

func TestAddedOwnerKeepsFileAlive(t *testing.T) {
	f := newFile(1)
	if err := f.addOwner(2); err != nil {
		t.Fatal(err)
	}
	if f.removeOwner(1) || f.status != active {
		t.Fatal("removing the first owner scheduled deletion of a shared file")
	}
	if !f.removeOwner(2) {
		t.Fatal("removing the remaining owner did not schedule deletion")
	}
}

func TestConcurrentAddAndRemove(t *testing.T) {
	f := newFile(1)
	start := make(chan struct{})
	added := make(chan error, 1)
	removed := make(chan bool, 1)
	go func() {
		<-start
		added <- f.addOwner(2)
	}()
	go func() {
		<-start
		removed <- f.removeOwner(1)
	}()
	close(start)
	err, scheduled := <-added, <-removed

	if scheduled {
		if err != errDeleting || f.status != deleting || len(f.owners) != 0 {
			t.Fatalf("removal won: add returned %v, status %q, owners %v", err, f.status, f.owners)
		}
		return
	}
	_, hasNewOwner := f.owners[2]
	if err != nil || f.status != active || len(f.owners) != 1 || !hasNewOwner {
		t.Fatalf("addition won: add returned %v, status %q, owners %v", err, f.status, f.owners)
	}
}
