// Assemble la vCard 3.0 : lignes logiques de lignes.txt (une par ligne),
// PHOTO en base64, repli à 75 octets sans couper un caractère UTF-8, CRLF.
package main

import (
	"bufio"
	"encoding/base64"
	"os"
	"strings"
	"unicode/utf8"
)

func fold(w *bufio.Writer, l string) {
	lim := 75
	for len(l) > lim {
		i := lim
		for i > 0 && !utf8.RuneStart(l[i]) {
			i--
		}
		w.WriteString(l[:i] + "\r\n ")
		l = l[i:]
		lim = 74 // l'espace de continuation compte dans les 75 octets
	}
	w.WriteString(l + "\r\n")
}

func main() {
	txt, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	jpg, err := os.ReadFile(os.Args[2])
	if err != nil {
		panic(err)
	}
	w := bufio.NewWriter(os.Stdout)
	for _, l := range strings.Split(strings.TrimRight(string(txt), "\n"), "\n") {
		if l == "PHOTO" {
			l = "PHOTO;ENCODING=b;TYPE=JPEG:" + base64.StdEncoding.EncodeToString(jpg)
		}
		fold(w, l)
	}
	if err := w.Flush(); err != nil {
		panic(err)
	}
}
