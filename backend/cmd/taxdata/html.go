package main

import (
	"html"
	"regexp"
	"strconv"
	"strings"
)

var (
	htmlRow   = regexp.MustCompile(`(?is)<tr\b[^>]*>(.*?)</tr>`)
	htmlCell  = regexp.MustCompile(`(?is)<t([dh])\b([^>]*)>(.*?)</t[dh]>`)
	htmlSpan  = regexp.MustCompile(`(?i)colspan\s*=\s*["']?(\d+)`)
	htmlBreak = regexp.MustCompile(`(?i)<br\s*/?>`)
	htmlTag   = regexp.MustCompile(`(?s)<[^>]*>`)
)

// rowsOf reads the rows of the HTML tables in a page as text, a cell that spans columns repeated for each, a line
// break in a cell as "/". Enough for the plain tables the offices export, not for HTML at large.
func rowsOf(page string) [][]string {
	var rows [][]string
	for _, tr := range htmlRow.FindAllStringSubmatch(page, -1) {
		var row []string
		for _, td := range htmlCell.FindAllStringSubmatch(tr[1], -1) {
			text := htmlTag.ReplaceAllString(htmlBreak.ReplaceAllString(td[3], "/"), "")
			text = strings.Join(strings.Fields(strings.ReplaceAll(html.UnescapeString(text), " ", " ")), " ")
			span := 1
			if m := htmlSpan.FindStringSubmatch(td[2]); m != nil {
				if n, err := strconv.Atoi(m[1]); err == nil && n > 1 {
					span = n
				}
			}
			for range span {
				row = append(row, text)
			}
		}
		rows = append(rows, row)
	}
	return rows
}

// windows1252 is what the code page puts at 0x80 to 0x9F; elsewhere its bytes are those of Latin-1.
var windows1252 = [32]rune{
	'€', 0xFFFD, '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', 0xFFFD, 'Ž', 0xFFFD,
	0xFFFD, '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', 0xFFFD, 'ž', 'Ÿ',
}

// fromWindows1252 decodes text in the code page Excel writes its HTML exports in.
func fromWindows1252(b []byte) string {
	var s strings.Builder
	s.Grow(len(b))
	for _, c := range b {
		switch {
		case c < 0x80:
			s.WriteByte(c)
		case c < 0xA0:
			s.WriteRune(windows1252[c-0x80])
		default:
			s.WriteRune(rune(c))
		}
	}
	return s.String()
}
