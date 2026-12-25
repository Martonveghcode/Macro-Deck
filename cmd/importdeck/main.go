// Command importdeck creates a new, dry-run deck from the selected active profile.
package main

import (
	"encoding/json"
	"log"
	"macrodeck/internal/config"
	"macrodeck/internal/keyweft"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: importdeck BACKUP NEW-DECK.json")
	}
	raw, err := config.Read(os.Args[1], 8<<20)
	if err != nil {
		log.Fatal(err)
	}
	deck, err := keyweft.Import(raw, keyweft.MainSelection())
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.OpenFile(os.Args[2], os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		log.Fatal(err)
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err = enc.Encode(deck); err != nil {
		log.Fatal(err)
	}
	if err = f.Close(); err != nil {
		log.Fatal(err)
	}
}
