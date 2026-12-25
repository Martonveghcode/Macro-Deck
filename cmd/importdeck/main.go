// Command importdeck creates a new, dry-run deck from the selected active profile.
package main

import (
	"encoding/json"
	"log"
	"macrodeck/internal/config"
	"macrodeck/internal/keyweft"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatal("usage: importdeck BACKUP NEW-DECK.json [SCAN ...]")
	}
	raw, err := config.Read(os.Args[1], 8<<20)
	if err != nil {
		log.Fatal(err)
	}
	var scans []uint16
	for _, s := range os.Args[3:] {
		n, err := strconv.ParseUint(s, 10, 16)
		if err != nil {
			log.Fatal("invalid scan code")
		}
		scans = append(scans, uint16(n))
	}
	picks, err := keyweft.Selection(raw, scans)
	if err != nil {
		log.Fatal(err)
	}
	deck, err := keyweft.Import(raw, picks)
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
