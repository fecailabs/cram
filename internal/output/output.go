package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/fecailabs/cram/internal/attack"
)

func quote(value string) string {
	var builder strings.Builder
	builder.WriteByte('"')
	for _, char := range value {
		switch char {
		case '"':
			builder.WriteString("\\\"")
		case '\\':
			builder.WriteString("\\\\")
		case '\n':
			builder.WriteString("\\n")
		case '\r':
			builder.WriteString("\\r")
		case '\t':
			builder.WriteString("\\t")
		default:
			if char < 0x20 {
				builder.WriteString(fmt.Sprintf("\\u%04x", char))
			} else {
				builder.WriteRune(char)
			}
		}
	}
	builder.WriteByte('"')
	return builder.String()
}

func Found(writer io.Writer, found []attack.Found, asJSON, color bool) {
	if asJSON {
		fmt.Fprint(writer, "[")
		for index, credential := range found {
			comma := ","
			if index+1 == len(found) {
				comma = ""
			}
			fmt.Fprintf(writer, "{\"user\":%s,\"pass\":%s}%s", quote(credential.User), quote(credential.Pass), comma)
		}
		fmt.Fprintln(writer, "]")
		return
	}
	for _, credential := range found {
		if color {
			fmt.Fprintf(writer, "\x1b[32m[+]\x1b[0m %s : %s\n", credential.User, credential.Pass)
		} else {
			fmt.Fprintf(writer, "[+] %s : %s\n", credential.User, credential.Pass)
		}
	}
}

func Lines(writer io.Writer, words []string) {
	for _, word := range words {
		fmt.Fprintln(writer, word)
	}
}
