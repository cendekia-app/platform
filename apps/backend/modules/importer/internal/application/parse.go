package application

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"io"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Parse bounds the compressed input before opening a random-access ZIP reader.
func Parse(file io.Reader, name, kind string) ([]Row, error) {
	b, err := io.ReadAll(io.LimitReader(file, maxFile+1))
	if len(b) > maxFile {
		return nil, ErrSize
	}
	if err != nil {
		return nil, ErrRead
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".csv":
		for _, s := range sheets {
			if s.kind == kind {
				return parseCSV(b, s)
			}
		}
	case ".xlsx":
		return readWorkbook(b, kind)
	}
	return nil, ErrType
}

func parseCSV(b []byte, s sheet) ([]Row, error) {
	if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
		return nil, ErrRead
	}
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	header := firstRecord(b)
	if len(b) == 0 || len(bytes.TrimSpace(header)) == 0 {
		return nil, ErrSheet
	}
	rd := csv.NewReader(bytes.NewReader(b))
	rd.FieldsPerRecord = -1
	if bytes.Count(header, []byte(";")) > bytes.Count(header, []byte(",")) {
		rd.Comma = ';'
	}
	if err := checkWidth(b, rd.Comma); err != nil {
		return nil, err
	}
	t := table{def: s}
	line, next, offset := 0, 1, int64(0)
	for {
		fields, err := rd.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, ErrRead
		}
		// The reader skips empty lines. Count them, so a row keeps the number the spreadsheet shows.
		start, _ := rd.FieldPos(0)
		line += 1 + start - next
		next += bytes.Count(b[offset:rd.InputOffset()], []byte("\n"))
		offset = rd.InputOffset()
		if len(fields) > maxColumns || line < 1 || line > maxRows+1 {
			return nil, ErrLimit
		}
		cells := make([]cell, len(fields))
		for i, f := range fields {
			cells[i].raw = f
		}
		if err = t.add(int32(line), cells); err != nil {
			return nil, err
		}
	}
	return t.rows, nil
}

type parts map[string]*zip.File

func unpack(b []byte) (parts, error) {
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil || len(z.File) > 2048 || !bytes.HasPrefix(b, []byte("PK\x03\x04")) {
		return nil, ErrRead
	}
	files := parts{}
	left := int64(maxExpanded)
	for _, f := range z.File {
		if f.FileInfo().IsDir() && f.UncompressedSize64 == 0 {
			continue
		}
		if files[f.Name] != nil || path.Clean(f.Name) != f.Name {
			return nil, ErrRead
		}
		if strings.HasSuffix(strings.ToLower(f.Name), "vbaproject.bin") {
			return nil, ErrType
		}
		if f.UncompressedSize64 > uint64(left) {
			return nil, ErrSize
		}
		r, e := f.Open()
		if e != nil {
			return nil, ErrRead
		}
		n, e := io.Copy(io.Discard, io.LimitReader(r, left+1))
		closeErr := r.Close()
		left -= n
		if left < 0 {
			return nil, ErrSize
		}
		if e != nil || closeErr != nil {
			return nil, ErrRead
		}
		files[f.Name] = f
	}
	return files, nil
}

func attr(e xml.StartElement, k string) string {
	for _, a := range e.Attr {
		if a.Name.Local == k {
			return a.Value
		}
	}
	return ""
}

// Walk tokens instead of decoding attacker-controlled trees or resolving entities.
func (p parts) walk(name, root string, visit func(xml.Token) error) error {
	f := p[name]
	if f == nil {
		return ErrRead
	}
	r, e := f.Open()
	if e != nil {
		return ErrRead
	}
	defer r.Close()
	// Limit how much the decoder can buffer before it returns a token.
	limited := &io.LimitedReader{R: r}
	d := xml.NewDecoder(limited)
	depth := 0
	seen := false
	for {
		limited.N = 16 << 10
		tok, e := d.Token()
		if limited.N == 0 {
			return ErrSize
		}
		if complete(e, seen, depth) {
			return nil
		}
		if e != nil {
			return ErrRead
		}
		switch v := tok.(type) {
		case xml.Directive:
			return ErrRead
		case xml.StartElement:
			if badRoot(depth, seen, v, root) {
				return ErrRead
			}
			seen = true
			depth++
			if depth > 64 {
				return ErrRead
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if outside(depth, v) {
				return ErrRead
			}
		}
		if e = visit(tok); e != nil {
			return e
		}
	}
}

func readWorkbook(b []byte, kind string) ([]Row, error) {
	p, e := unpack(b)
	if e != nil {
		return nil, e
	}
	e = p.walk("[Content_Types].xml", "Types", func(tok xml.Token) error {
		if v, ok := tok.(xml.StartElement); ok && strings.Contains(strings.ToLower(attr(v, "ContentType")), "macroenabled") {
			return ErrType
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	links, e := p.links()
	if e != nil {
		return nil, e
	}
	return p.sheets(links, kind)
}

func (p parts) links() (map[string]string, error) {
	links := map[string]string{}
	e := p.walk("xl/_rels/workbook.xml.rels", "Relationships", func(tok xml.Token) error {
		if v, ok := tok.(xml.StartElement); ok && v.Name.Local == "Relationship" {
			if attr(v, "TargetMode") == "External" {
				return ErrRead
			}
			target := attr(v, "Target")
			if strings.HasPrefix(target, "/") {
				target = target[1:]
			} else {
				target = path.Join("xl", target)
			}
			id := attr(v, "Id")
			if links[id] != "" || len(links) > 2048 {
				return ErrRead
			}
			links[id] = target
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	return links, nil
}

func (p parts) sheets(links map[string]string, kind string) ([]Row, error) {
	ids := map[string]string{}
	epoch := false
	e := p.walk("xl/workbook.xml", "workbook", func(tok xml.Token) error {
		if v, ok := tok.(xml.StartElement); ok {
			switch v.Name.Local {
			case "workbookPr":
				epoch, _ = strconv.ParseBool(attr(v, "date1904"))
			case "sheet":
				name := key(attr(v, "name"))
				if ids[name] != "" || len(ids) > 2048 {
					return ErrRead
				}
				ids[name] = attr(v, "id")
			}
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	if !knownSheet(ids, kind) {
		return nil, ErrSheet
	}
	shared, err := p.strings()
	if err != nil {
		return nil, err
	}
	var rows []Row

	used := map[string]bool{}
	for _, s := range sheets {
		id, ok := ids[key(s.name)]
		if !ok {
			continue
		}
		part := links[id]
		if used[part] || !strings.HasPrefix(part, "xl/worksheets/") {
			return nil, ErrRead
		}
		used[part] = true
		t := table{def: s, date1904: epoch}
		if err = p.readSheet(part, &t, shared); err != nil {
			return nil, err
		}

		rows = append(rows, t.rows...)
	}

	return rows, nil
}

func knownSheet(ids map[string]string, kind string) bool {
	found := false
	for _, s := range sheets {
		if _, ok := ids[key(s.name)]; ok {
			if kind != "workbook" && kind != s.kind {
				return false
			}
			found = true
		}
	}
	return found
}

// Keep one extra rune for the cell-too-long diagnostic, including rich text
// split over multiple runs. Never retain a reference to the decoder buffer.
type cellText struct {
	strings.Builder
	chars int
}

func (b *cellText) appendText(v []byte) {
	for len(v) > 0 && b.chars < 501 {
		_, size := utf8.DecodeRune(v)
		_, _ = b.Write(v[:size])
		b.chars++
		v = v[size:]
	}
}
func (b *cellText) Reset() { b.Builder.Reset(); b.chars = 0 }

func (p parts) strings() ([]string, error) {
	var out []string
	if p["xl/sharedStrings.xml"] == nil {
		return nil, nil
	}
	var b cellText
	remaining := 8 << 20
	inText, hint := false, false // rPh holds how to pronounce the text, not the text
	e := p.walk("xl/sharedStrings.xml", "sst", func(tok xml.Token) error {
		switch v := tok.(type) {
		case xml.StartElement:
			hint = hint || v.Name.Local == "rPh"
			inText = v.Name.Local == "t" && !hint
		case xml.CharData:
			if inText {
				b.appendText(v)
			}
		case xml.EndElement:
			inText = false
			hint = hint && v.Name.Local != "rPh"
			if v.Name.Local == "si" {
				remaining -= b.Len()
				if remaining < 0 || len(out) >= (maxRows+1)*maxColumns {
					return ErrLimit
				}
				out = append(out, b.String())
				b.Reset()
			}
		}
		return nil
	})
	return out, e
}

type sheetReader struct {
	t                  *table
	shared             []string
	n                  int32
	cells              []cell
	typ                string
	text               cellText
	row, cell, textual bool
	hint               bool
}

func (p parts) readSheet(part string, t *table, shared []string) error {
	r := sheetReader{t: t, shared: shared}
	err := p.walk(part, "worksheet", r.token)
	if err == nil && r.n == 0 {
		return ErrSheet
	}
	return err
}

func (r *sheetReader) token(tok xml.Token) error {
	switch v := tok.(type) {
	case xml.StartElement:
		return r.start(v)
	case xml.CharData:
		if r.textual {
			r.text.appendText(v)
		}
	case xml.EndElement:
		switch v.Name.Local {
		case "t", "v":
			r.textual = false
		case "rPh":
			r.hint = false
		case "c":
			return r.finish()
		case "row":
			r.row = false
			return r.t.add(r.n, r.cells)
		}
	}
	return nil
}

func (r *sheetReader) start(v xml.StartElement) error {
	switch v.Name.Local {
	case "row":
		return r.next(attr(v, "r"))
	case "c":
		if !r.row || r.cell {
			return ErrRead
		}
		r.cell = true
		r.typ = attr(v, "t")
		r.text.Reset()
		col, err := column(attr(v, "r"), len(r.cells), r.n)
		if err != nil {
			return err
		}
		for len(r.cells) < col {
			r.cells = append(r.cells, cell{})
		}
	case "f":
		if !r.cell {
			return ErrRead
		}
		r.cells[len(r.cells)-1].formula = true
	case "rPh":
		r.hint = true
	case "t", "v":
		r.textual = r.cell && !r.hint
	}
	return nil
}

func (r *sheetReader) next(ref string) error {
	if r.row {
		return ErrRead
	}
	r.row = true
	r.cells = nil
	next := int64(r.n) + 1
	if ref != "" {
		var e error
		next, e = strconv.ParseInt(ref, 10, 32)
		if e != nil || next <= int64(r.n) {
			return ErrRead
		}
	}
	if next > maxRows+1 {
		return ErrLimit
	}
	if r.n == 0 && next != 1 {
		return ErrSheet
	}
	r.n = int32(next)
	return nil
}

func column(ref string, prev int, n int32) (int, error) {
	col := prev + 1
	if ref != "" {
		col = 0
		for len(ref) > 0 && ref[0] >= 'A' && ref[0] <= 'Z' {
			col = 26*col + int(ref[0]-'A') + 1
			if col > maxColumns {
				return 0, ErrLimit
			}
			ref = ref[1:]
		}
		if col <= prev || ref != strconv.Itoa(int(n)) {
			return 0, ErrRead
		}
	}
	if col > maxColumns {
		return 0, ErrLimit
	}
	return col, nil
}

func (r *sheetReader) finish() error {
	r.cell = false
	c := &r.cells[len(r.cells)-1]
	if c.formula {
		return nil
	}
	c.raw = r.text.String()
	switch r.typ {
	case "s":
		i, e := strconv.Atoi(c.raw)
		if e != nil || i < 0 || i >= len(r.shared) {
			return ErrRead
		}
		c.raw = r.shared[i]
	case "", "n":
		c.number = true
	case "d":
		c.raw, _, _ = strings.Cut(c.raw, "T")
	case "inlineStr", "str":
	default:
		return ErrRead
	}
	return nil
}

func badRoot(depth int, seen bool, v xml.StartElement, root string) bool {
	return depth == 0 && (seen || v.Name.Local != root)
}

func outside(depth int, v xml.CharData) bool      { return depth == 0 && len(bytes.TrimSpace(v)) != 0 }
func complete(e error, seen bool, depth int) bool { return errors.Is(e, io.EOF) && seen && depth == 0 }

// firstRecord returns the header with its quoted fields blanked, so only real delimiters are left to count.
func firstRecord(b []byte) []byte {
	var out []byte
	quoted := false
	for _, c := range b {
		switch {
		case c == '"':
			quoted = !quoted
		case c == '\n' && !quoted:
			return out
		case quoted:
			c = 'x'
		}
		out = append(out, c)
	}
	return out
}

// Bound the field count before encoding/csv allocates a slice for every field
// in a record. Escaped quotes toggle twice. The CSV reader checks the grammar.
func checkWidth(b []byte, delimiter rune) error {
	quoted := false
	columns := 1
	for _, c := range b {
		switch rune(c) {
		case '"':
			quoted = !quoted
		case '\n':
			if !quoted {
				columns = 1
			}
		case delimiter:
			if !quoted {
				columns++
				if columns > maxColumns {
					return ErrLimit
				}
			}
		}
	}
	return nil
}
