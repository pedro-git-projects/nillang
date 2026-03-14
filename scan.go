package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

type SourceScanner struct {
	Buffer []byte
}

func NewSourceScanner() *SourceScanner {
	return &SourceScanner{
		Buffer: make([]byte, 600),
	}
}

// TODO:
// Read the source code byte by byte
// check byte type and next byte type

// for this use two pointers, start and current
// the current will be used to group from the start

func (s *SourceScanner) ScanSource(sourcePath string) {
	src, err := os.Open(sourcePath)
	if err != nil {
		log.Printf("error reading from source file %s -- failed with %v", sourcePath, err)
	}
	for {
		n, err := src.Read(s.Buffer)
		if n > 0 {
			for i := 0; i < n; i++ {
				d := isDigit(rune(s.Buffer[i]))
				if d {
					fmt.Printf("Digit found! %s\n", string(s.Buffer[i]))
				}
				// fmt.Printf("read %v from byte number %v\n", s.Buffer[i], i)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
	}
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}
