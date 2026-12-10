package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/assessgap/assessgap/internal/pdftext"
)

// runText writes txt/DOCKET.txt for every pdf/DOCKET.pdf not yet converted.
func runText(dir string) error {
	names, err := filepath.Glob(filepath.Join(dir, "pdf", "*.pdf"))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "txt"), 0o755); err != nil {
		return err
	}
	wrote, failed := 0, 0
	for _, p := range names {
		out := filepath.Join(dir, "txt", strings.TrimSuffix(filepath.Base(p), ".pdf")+".txt")
		if _, err := os.Stat(out); err == nil {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		txt, err := pdftext.Text(b)
		if err != nil || strings.TrimSpace(txt) == "" {
			log.Printf("%s: no text (%v)", filepath.Base(p), err)
			failed++
			continue
		}
		if err := os.WriteFile(out, []byte(txt), 0o644); err != nil {
			return err
		}
		wrote++
	}
	log.Printf("wrote %d, failed %d", wrote, failed)
	return nil
}
