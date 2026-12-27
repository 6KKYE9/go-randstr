# go-randstr

要生成个随机 token 或口令短语，在网页上点生成器总觉得不踏实。

生成随机字符串或可读口令短语，默认从 crypto/rand 取熵，适合令牌、密码盐、演示口令。

## 安装

```bash
go build -o go-randstr.exe
```

## 用法

```bash
go-randstr -n 24                 # 24 位随机串（小写+大写+数字）
go-randstr -n 16 -sym            # 额外带符号
go-randstr -words 4 -sep _       # 4 个词拼成的可读口令，用下划线连接
go-randstr -lower -upper=false   # 只要小写
```

参数：

- `-n` 长度，默认 16
- `-lower/-upper/-digits` 是否包含对应字符集，默认都开
- `-sym` 是否包含符号，默认关
- `-words` 词数，大于 0 时忽略 `-n`，改生成可读短语
- `-sep` 短语分隔符，默认 `-`

## 说明

零依赖纯 Go，单文件即可运行。词表内置 12 个英文短词，组合足够日常演示用。
