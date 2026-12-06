package main

import "fmt"

type Param struct {
	name string
	p    float64
}

type User struct {
	name string
	avg  float64
}

func update(user *User, name string, params ...Param) bool {
	if len(params) == 0 {
		return false
	}

	sum := 0.0
	for _, param := range params {
		sum += param.p
	}
	*user = User{name: name, avg: sum / float64(len(params))}
	return true
}

func main() {
	user := &User{}
	if update(user, "John", Param{p: 1.0}, Param{p: 0.1}, Param{p: 0.1}) {
		fmt.Printf("%s %.1f\n", user.name, user.avg)
	}
}
