package main

import (
	"strings"
	"testing"
)

func TestRandStringLength(t *testing.T) {
	s, err := randString("abc", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != 10 {
		t.Fatalf("长度应为 10，实际 %d", len(s))
	}
}

func TestRandStringZeroLength(t *testing.T) {
	if _, err := randString("abc", 0); err == nil {
		t.Fatal("长度 0 应当报错")
	}
}

func TestRandStringCharset(t *testing.T) {
	s, err := randString("ab", 200)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range s {
		if r != 'a' && r != 'b' {
			t.Fatalf("出现非法字符 %c", r)
		}
	}
}

func TestPhraseSeparator(t *testing.T) {
	p, err := phrase("3", "+")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(p, "+") != 2 {
		t.Fatalf("3 个词应含 2 个分隔符，实际 %q", p)
	}
}
