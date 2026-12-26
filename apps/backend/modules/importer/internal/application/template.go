package application

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"strings"
)

const (
	mainNS    = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
	relNS     = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	packageNS = "http://schemas.openxmlformats.org/package/2006/"
	sheetType = "application/vnd.openxmlformats-officedocument.spreadsheetml."
)

func Template(kind string, asCSV bool, grades []string) ([]byte, error) {
	selected := []sheet{{name: "Petunjuk", columns: []string{"Isi satu baris per orang atau rombel. Kolom bertanda * wajib diisi. Ketik nomor identitas sebagai teks. Gunakan tanggal DD/MM/YYYY."}}}
	for _, s := range sheets {
		if kind == s.kind && asCSV {
			var b bytes.Buffer
			w := csv.NewWriter(&b)
			if err := w.Write(s.columns); err != nil {
				return nil, fmt.Errorf("write template: %w", err)
			}
			w.Flush()
			return b.Bytes(), w.Error()
		}
		if kind == "workbook" || s.kind == kind {
			selected = append(selected, s)
		}
	}
	if asCSV || len(selected) == 1 {
		return nil, ErrType
	}
	return buildWorkbook(selected, grades, func(z *zip.Writer, name string, s sheet) error { return part(z, name, worksheet(s, grades)) })
}

func buildWorkbook(selected []sheet, grades []string, write func(*zip.Writer, string, sheet) error) ([]byte, error) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	var wb, rels, types strings.Builder
	fmt.Fprintf(&wb, `<workbook xmlns="%s" xmlns:r="%s"><sheets>`, mainNS, relNS)
	fmt.Fprintf(&rels, `<Relationships xmlns="%srelationships"><Relationship Id="styles" Type="%s/styles" Target="styles.xml"/>`, packageNS, relNS)
	fmt.Fprintf(&types, `<Types xmlns="%scontent-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="%ssheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="%sstyles+xml"/>`, packageNS, sheetType, sheetType)
	for i, s := range selected {
		id := i + 1
		fmt.Fprintf(&wb, `<sheet name="%s" sheetId="%d" r:id="r%d"/>`, s.name, id, id)
		fmt.Fprintf(&rels, `<Relationship Id="r%d" Type="%s/worksheet" Target="worksheets/sheet%d.xml"/>`, id, relNS, id)
		fmt.Fprintf(&types, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="%sworksheet+xml"/>`, id, sheetType)
		if err := write(z, fmt.Sprintf("xl/worksheets/sheet%d.xml", id), s); err != nil {
			return nil, fmt.Errorf("write template: %w", err)
		}
	}
	wb.WriteString("</sheets>")
	if useGradeRange(grades) {
		fmt.Fprintf(&wb, `<definedNames><definedName name="TingkatKelas">Petunjuk!$A$2:$A$%d</definedName></definedNames>`, len(grades)+1)
	}
	for _, f := range [][2]string{
		{"[Content_Types].xml", types.String() + "</Types>"},
		{"_rels/.rels", fmt.Sprintf(`<Relationships xmlns="%srelationships"><Relationship Id="r1" Type="%s/officeDocument" Target="xl/workbook.xml"/></Relationships>`, packageNS, relNS)},
		{"xl/workbook.xml", wb.String() + "</workbook>"},
		{"xl/_rels/workbook.xml.rels", rels.String() + "</Relationships>"},
		{"xl/styles.xml", `<styleSheet xmlns="` + mainNS + `"><fonts count="1"><font><sz val="11"/><name val="Calibri"/></font></fonts><fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills><borders count="1"><border/></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="3"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="49" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/><xf numFmtId="14" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/></cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`},
	} {
		if err := part(z, f[0], f[1]); err != nil {
			return nil, fmt.Errorf("write template: %w", err)
		}
	}
	if err := z.Close(); err != nil {
		return nil, fmt.Errorf("close workbook: %w", err)
	}
	return b.Bytes(), nil
}

func part(z *zip.Writer, name, body string) error {
	w, e := z.Create(name)
	if e != nil {
		return fmt.Errorf("create part: %w", e)
	}
	_, e = w.Write([]byte(body))
	if e != nil {
		return fmt.Errorf("write part: %w", e)
	}
	return nil
}

// Excel inline lists treat commas and quotes as syntax and cap the list at
// 255 characters. Store custom labels as text cells when they need a range.
func useGradeRange(grades []string) bool {
	joined := strings.Join(grades, ",")
	return len(joined) > 255 || strings.ContainsAny(joined, `";`) || strings.Count(joined, ",") >= len(grades) && len(grades) > 0
}

func worksheet(s sheet, grades []string) string {
	var cols, headers, rules strings.Builder
	count := 0
	for i, label := range s.columns {
		col := strings.TrimSuffix(label, "*")
		letter := 'A' + rune(i)
		style := 0
		if identifier(col) || strings.HasPrefix(col, "No. HP") {
			style = 1
		}
		fmt.Fprintf(&cols, `<col min="%d" max="%d" width="26" customWidth="1" style="%d"/>`, i+1, i+1, style)
		fmt.Fprintf(&headers, `<c r="%c1" t="inlineStr"><is><t>%s</t></is></c>`, letter, label)
		var list []string
		for _, o := range choices[col] {
			list = append(list, o.label)
		}
		if col == "Tingkat" {
			list = grades
		}
		if len(list) > 0 {
			count++
			fmt.Fprintf(&rules, `<dataValidation type="list" allowBlank="1" showErrorMessage="1" sqref="%c2:%c5001"><formula1>`, letter, letter)
			if col == "Tingkat" && useGradeRange(grades) {
				rules.WriteString("TingkatKelas</formula1></dataValidation>")
				continue
			}
			rules.WriteString(`"`)
			_ = xml.EscapeText(&rules, []byte(strings.Join(list, ",")))
			rules.WriteString(`"</formula1></dataValidation>`)
		}
	}
	headers.WriteString("</row>")
	if s.name == "Petunjuk" && useGradeRange(grades) {
		for i, grade := range grades {
			fmt.Fprintf(&headers, `<row r="%d"><c r="A%d" t="inlineStr"><is><t>`, i+2, i+2)
			_ = xml.EscapeText(&headers, []byte(grade))
			headers.WriteString("</t></is></c></row>")
		}
	}
	validations := ""
	if count > 0 {
		validations = fmt.Sprintf(`<dataValidations count="%d">%s</dataValidations>`, count, rules.String())
	}
	return fmt.Sprintf(`<worksheet xmlns="%s"><cols>%s</cols><sheetData><row r="1">%s</sheetData>%s</worksheet>`, mainNS, cols.String(), headers.String(), validations)
}
