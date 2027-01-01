package version

import "strings"

// Version 是当前程序版本。发布构建会用 tag 覆盖这个值。
var Version = "0.1.7"

// Current 返回去掉 v 前缀后的版本号。
func Current() string {
	return Normalize(Version)
}

// Normalize 去掉空白和开头的 v。
func Normalize(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	return v
}
