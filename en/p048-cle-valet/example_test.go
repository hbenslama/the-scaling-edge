package valet_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p048-cle-valet"
)

func Example() {
	s := valet.NewSigner([]byte("storage-secret"))
	now := time.Unix(1_800_000_000, 0)
	u := s.Grant("PUT", "/posters/e42.jpg", 5*time.Minute, now)

	fmt.Println("upload:", s.Check("PUT", u, now.Add(time.Minute)))
	fmt.Println("read:", s.Check("GET", u, now.Add(time.Minute)))
	fmt.Println("later:", s.Check("PUT", u, now.Add(time.Hour)))
	// Output:
	// upload: <nil>
	// read: invalid signature
	// later: key expired
}
