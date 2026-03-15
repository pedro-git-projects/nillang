package main

import "fmt"

type TokenType int
type Lexeme []rune

type Token struct {
	TokenType TokenType
	Lexeme    Lexeme
}

func (t Token) String() string {
	return fmt.Sprintf("'%v', %v", t.TokenType, t.Lexeme)
}

const (
	DIGIT TokenType = iota
	TEXT
)
