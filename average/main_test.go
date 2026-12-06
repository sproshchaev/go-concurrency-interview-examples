package main

import (
	"math"
	"testing"
)

func TestUpdate(t *testing.T) {
	user := &User{name: "existing", avg: 9}
	if !update(user, "John", Param{p: 1}, Param{p: 0.1}, Param{p: 0.1}) {
		t.Fatal("update rejected nonempty input")
	}
	if user.name != "John" || !(math.Abs(user.avg-0.4) <= 1e-12) {
		t.Fatalf("updated user: %+v", user)
	}
	before := *user
	if update(user, "unused") || *user != before {
		t.Fatalf("empty update changed the user: %+v", user)
	}
	if !update(user, "John", Param{p: -2}) || user.avg != -2 {
		t.Fatalf("single value: %+v", user)
	}
}
