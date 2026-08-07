// go-randstr 生成随机字符串或可读口令短语，支持多种字符集与长度，
// 默认从 crypto/rand 取熵，适合一次性令牌、密码盐、演示口令等场景。
package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"math/big"
	"os"
)

const (
	lower   = "abcdefghijklmnopqrstuvwxyz"
	upper   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits  = "0123456789"
	symbols = "!@#$%^&*()-_=+[]{};:,.<>?"
)

func charset(useLower, useUpper, useDigits, useSymbols bool) string {
	s := ""
	if useLower {
		s += lower
	}
	if useUpper {
		s += upper
	}
	if useDigits {
		s += digits
	}
	if useSymbols {
		s += symbols
	}
	if s == "" {
		s = lower + upper + digits
	}
	return s
}

// randString 从给定字符集安全取 n 个字符。
func randString(set string, n int) (string, error) {
	if n <= 0 {
		return "", fmt.Errorf("长度必须大于 0")
	}
	if len(set) == 0 {
		return "", fmt.Errorf("字符集为空")
	}
	out := make([]byte, n)
	max := big.NewInt(int64(len(set)))
	for i := 0; i < n; i++ {
		idx, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = set[idx.Int64()]
	}
	return string(out), nil
}

// phrase 生成由若干词拼成的可读口令，词取自内置小词表。
func phrase(words, sep string) (string, error) {
	dict := []string{"river", "cloud", "stone", "maple", "tiger", "ocean", "frost", "ember", "quartz", "willow", "comet", "cipher"}
	count := 4
	if words != "" {
		if n, err := parseIntSafe(words); err == nil && n > 0 {
			count = n
		}
	}
	var b []byte
	for i := 0; i < count; i++ {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(dict))))
		if err != nil {
			return "", err
		}
		b = append(b, dict[idx.Int64()]...)
		if i < count-1 {
			b = append(b, sep...)
		}
	}
	return string(b), nil
}

func parseIntSafe(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}

func main() {
	length := flag.Int("n", 16, "生成字符串长度")
	lowerF := flag.Bool("lower", true, "包含小写字母")
	upperF := flag.Bool("upper", true, "包含大写字母")
	digitsF := flag.Bool("digits", true, "包含数字")
	symF := flag.Bool("sym", false, "包含符号")
	wordsF := flag.Int("words", 0, "生成可读口令短语的词数（>0 时忽略 -n）")
	sep := flag.String("sep", "-", "短语分隔符")
	flag.Parse()

	if *wordsF > 0 {
		res, err := phrase(fmt.Sprintf("%d", *wordsF), *sep)
		if err != nil {
			fmt.Fprintln(os.Stderr, "错误:", err)
			os.Exit(1)
		}
		fmt.Println(res)
		return
	}

	set := charset(*lowerF, *upperF, *digitsF, *symF)
	res, err := randString(set, *length)
	if err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
	fmt.Println(res)
}
