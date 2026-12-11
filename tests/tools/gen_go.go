// gen_go runs Go mime.ParseMediaType / FormatMediaType over a corpus.
// Input: one escaped media type per line. Output: input<TAB>result lines, where result is
//   OK<TAB>type<TAB>sorted name=value pairs joined by US (0x1f)<TAB>formatted
// or ERR<TAB>message<TAB>type.
// Also converts the WPT mime-types.json: go run gen_go.go wpt mime-types.json out_wpt.tsv
package main

import (
	"encoding/json"
	"fmt"
	"mime"
	"os"
	"sort"
	"strings"
)

func esc(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\t", "\\t")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	return s
}

func unesc(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 't':
				b.WriteByte('\t')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			default:
				b.WriteByte(s[i])
			}
		} else {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func main() {
	if os.Args[1] == "wpt" {
		raw, _ := os.ReadFile(os.Args[2])
		var items []json.RawMessage
		json.Unmarshal(raw, &items)
		out, _ := os.Create(os.Args[3])
		defer out.Close()
		for _, it := range items {
			var m struct {
				Input  *string `json:"input"`
				Output *string `json:"output"`
			}
			if json.Unmarshal(it, &m) != nil || m.Input == nil {
				continue
			}
			o := "FAIL"
			if m.Output != nil {
				o = "OK:" + *m.Output
			}
			fmt.Fprintf(out, "%s\t%s\n", esc(*m.Input), esc(o))
		}
		return
	}
	raw, _ := os.ReadFile(os.Args[1])
	out, _ := os.Create(os.Args[2])
	defer out.Close()
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		if line == "" {
			continue
		}
		in := unesc(line)
		t, params, err := mime.ParseMediaType(in)
		if err != nil {
			fmt.Fprintf(out, "%s\tERR\t%s\t%s\n", esc(in), esc(err.Error()), esc(t))
			continue
		}
		var keys []string
		for k := range params {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var pairs []string
		for _, k := range keys {
			pairs = append(pairs, k+"="+params[k])
		}
		fmt.Fprintf(out, "%s\tOK\t%s\t%s\t%s\n", esc(in), esc(t), esc(strings.Join(pairs, "\x1f")), esc(mime.FormatMediaType(t, params)))
	}
}
