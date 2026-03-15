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
		Buffer: make([]byte, 1024),
	}
}

func (s *SourceScanner) Tokenize(sourcePath string) {
	src, err := os.Open(sourcePath)
	if err != nil {
		log.Printf("error reading from source file %s -- failed with %v", sourcePath, err)
	}
	defer src.Close()
	for {
		n, err := src.Read(s.Buffer)
		if n > 0 {
			i := 0
			for i < n {
				start := i
				t := getTokenType(s.Buffer[i])
				for i < n && getTokenType(s.Buffer[i]) == t {
					i++
				}
				token := s.Buffer[start:i] // <- everything consumed from start up to i is a single token
				fmt.Printf("Token grouping: %s\n", string(token))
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

func getTokenType(b byte) TokenType {
	t1 := isDigit(b)
	if t1 == DIGIT {
		return t1
	}
	return TEXT
}

func isDigit(b byte) TokenType {
	switch {
	case b >= '0' && b <= '9':
		return DIGIT
	default:
		return TEXT
	}
}
