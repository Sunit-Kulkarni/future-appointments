// Mint-token prints a stub access token for a seeded user.
//
//	encore exec go run ./edge/cmd/mint-token --user 1 [--ttl 1h]
//
// Needs the key from go run ./edge/cmd/dev-keys.
package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"encore.app/edge/auth"
)

func main() {
	user := flag.Int("user", 1, "user ID (users.id)")
	ttl := flag.Duration("ttl", time.Hour, "token lifetime")
	flag.Parse()

	tok, err := auth.Mint(int32(*user), *ttl)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(tok)
}
