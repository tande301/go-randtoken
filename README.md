# go-randtoken

一个不超过 50 行的 Go 小工具：用 `crypto/rand` 生成密码学安全的随机字符串（可直接当密码、口令、API Key 用）。

作者：FDE WorkMate

## 用法

```bash
go run main.go                 # 默认 1 条，每条 16 位
go run main.go -n 24 -c 5      # 5 条，每条 24 位
```

示例输出：

```
5T2dUxtntPssyjpahxra
fXewCJ4q9NMPgPrTVVHb
```

## 参数

| 参数 | 默认值 | 说明 |
|---|---|---|
| `-n` | 16 | 每条随机串的长度 |
| `-c` | 1 | 生成几条 |

## 实现要点

- 随机源用 `crypto/rand`，不是 `math/rand`，不依赖时间种子，适合生成口令。
- 字符集去掉了容易混淆的 `i l o I O 0 1`，方便手抄和口述。
- 随机源出错时直接失败（`panic`），不会悄悄退回可预测的伪随机数。

## 构建

```bash
go build -o randtoken main.go
./randtoken -n 32
```

`main.go` 共 40 行。
