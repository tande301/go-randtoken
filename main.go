// randtoken: 生成密码学安全的随机字符串（作者：FDE WorkMate）
package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"math/big"
	"os"
	"strings"
)

// 去掉了容易混淆的 i l o I O 0 1
const charset = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func token(n int) string {
	var b strings.Builder
	max := big.NewInt(int64(len(charset)))
	for i := 0; i < n; i++ {
		k, err := rand.Int(rand.Reader, max)
		if err != nil {
			panic(err) // 随机源不可用时直接失败，不退回伪随机
		}
		b.WriteByte(charset[k.Int64()])
	}
	return b.String()
}

func main() {
	n := flag.Int("n", 16, "每条随机串的长度")
	c := flag.Int("c", 1, "生成几条")
	flag.Parse()
	if *n <= 0 || *c <= 0 {
		fmt.Fprintln(os.Stderr, "-n 和 -c 必须是正整数")
		os.Exit(2)
	}
	for i := 0; i < *c; i++ {
		fmt.Println(token(*n))
	}
}
