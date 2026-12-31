package core

import (
	"strings"
	"unicode"

	"google.golang.org/protobuf/compiler/protogen"
)

// entityDir は entityのprotoを置くディレクトリ。buf.yamlのmodules.path(proto)からの相対パス。
const entityDir = "entity/"

// apiDir は APIのprotoを置くディレクトリ。buf.yamlのmodules.path(proto)からの相対パス。
const apiDir = "rpc/api/"

// IsEntity は proto/entityの下にあるファイルかどうかを返す。
func IsEntity(file *protogen.File) bool {
	return strings.HasPrefix(file.Desc.Path(), entityDir)
}

// IsAPI は proto/rpc/apiの下にあるファイルかどうかを返す。
func IsAPI(file *protogen.File) bool {
	return strings.HasPrefix(file.Desc.Path(), apiDir)
}

// ToSnakeCase は message名をsnake_caseに変える(例: UserItem → user_item)。
func ToSnakeCase(s string) string {
	rs := []rune(s)
	var b strings.Builder
	for i, r := range rs {
		if i > 0 && unicode.IsUpper(r) && rs[i-1] != '_' {
			// 略語の途中では区切らない(例: HTTPLog → http_log)
			nextLower := i+1 < len(rs) && unicode.IsLower(rs[i+1])
			if !unicode.IsUpper(rs[i-1]) || nextLower {
				b.WriteByte('_')
			}
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// LowerFirst は 先頭の文字を小文字に変える(例: UserHandler → userHandler)。
func LowerFirst(s string) string {
	r := []rune(s)
	r[0] = unicode.ToLower(r[0])
	return string(r)
}
