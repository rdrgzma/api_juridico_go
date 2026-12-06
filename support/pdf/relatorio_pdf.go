package pdf

import (
	"bytes"
	"fmt"
	"strings"
)

// Doc constrói um PDF 1.4 A4 (595x842 pt) multi-página em Go puro,
// usando Helvetica/Helvetica-Bold com WinAnsiEncoding (suporte a acentuação PT-BR).
type Doc struct {
	pages      []bytes.Buffer
	cur        *bytes.Buffer
	y          float64
	footerLeft string
}

const (
	pageWidth  = 595.0
	pageHeight = 842.0
	marginX    = 42.0
	topY       = 795.0
	bottomY    = 56.0
)

func New(footerLeft string) *Doc {
	d := &Doc{footerLeft: footerLeft}
	d.AddPage()
	return d
}

func (d *Doc) AddPage() {
	d.pages = append(d.pages, bytes.Buffer{})
	d.cur = &d.pages[len(d.pages)-1]
	d.y = topY
}

func (d *Doc) ensureSpace(needed float64) {
	if d.y-needed < bottomY {
		d.AddPage()
	}
}

// HeaderBanner desenha a faixa superior escura com título, subtítulo e metadados encapsulados sem corte de texto.
func (d *Doc) HeaderBanner(title, subtitle string, metaLines ...string) {
	innerW := pageWidth - 2*marginX - 28
	titleMaxChars := int(innerW / (13.0 * 0.56))
	subMaxChars := int(innerW / (9.0 * 0.53))
	metaMaxChars := int(innerW / (8.5 * 0.53))

	titleLines := wrapText(title, titleMaxChars)
	subLines := []string{}
	if strings.TrimSpace(subtitle) != "" {
		subLines = wrapText(subtitle, subMaxChars)
	}
	var wrappedMeta []string
	for _, m := range metaLines {
		if strings.TrimSpace(m) != "" {
			wrappedMeta = append(wrappedMeta, wrapText(m, metaMaxChars)...)
		}
	}

	titleLH := 17.0
	subLH := 12.5
	metaLH := 12.0

	boxH := 24.0 + float64(len(titleLines))*titleLH + float64(len(subLines))*subLH
	if len(wrappedMeta) > 0 {
		boxH += 10.0 + float64(len(wrappedMeta))*metaLH
	}
	if boxH < 68.0 {
		boxH = 68.0
	}

	d.ensureSpace(boxH + 14)
	boxY := d.y - boxH + 14
	fmt.Fprintf(d.cur, "0.08 0.12 0.22 rg %.2f %.2f %.2f %.2f re f\n", marginX, boxY, pageWidth-2*marginX, boxH)
	fmt.Fprintf(d.cur, "0.31 0.36 0.85 rg %.2f %.2f %.2f 3.5 re f\n", marginX, boxY+boxH-3.5, pageWidth-2*marginX)

	curY := boxY + boxH - 22.0
	for _, line := range titleLines {
		d.drawText(marginX+14, curY, 13, true, "1 1 1", line)
		curY -= titleLH
	}
	for _, line := range subLines {
		d.drawText(marginX+14, curY, 9, false, "0.80 0.85 0.96", line)
		curY -= subLH
	}
	if len(wrappedMeta) > 0 {
		curY += 2.0
		fmt.Fprintf(d.cur, "0.24 0.30 0.45 RG 0.5 w %.2f %.2f m %.2f %.2f l S\n", marginX+14, curY, pageWidth-marginX-14, curY)
		curY -= 12.0
		for _, line := range wrappedMeta {
			d.drawText(marginX+14, curY, 8.5, false, "0.90 0.94 1.00", line)
			curY -= metaLH
		}
	}

	d.y = boxY - 16
}

// SummaryCards desenha até 4 blocos lado a lado com rótulo e valor.
func (d *Doc) SummaryCards(cards [][2]string) {
	if len(cards) == 0 {
		return
	}
	d.ensureSpace(54)
	gap := 8.0
	totalW := pageWidth - 2*marginX
	cardW := (totalW - gap*float64(len(cards)-1)) / float64(len(cards))
	cardH := 42.0
	yBottom := d.y - cardH + 8

	for i, c := range cards {
		x := marginX + float64(i)*(cardW+gap)
		fmt.Fprintf(d.cur, "0.96 0.97 0.99 rg %.2f %.2f %.2f %.2f re f\n", x, yBottom, cardW, cardH)
		fmt.Fprintf(d.cur, "0.85 0.88 0.93 RG 0.6 w %.2f %.2f %.2f %.2f re S\n", x, yBottom, cardW, cardH)
		d.drawText(x+8, yBottom+27, 7.5, false, "0.38 0.43 0.52", c[0])
		d.drawText(x+8, yBottom+11, 11, true, "0.08 0.12 0.20", c[1])
	}
	d.y = yBottom - 16
}

func (d *Doc) SectionTitle(title string) {
	innerW := pageWidth - 2*marginX - 16
	maxChars := int(innerW / (10.0 * 0.55))
	lines := wrapText(title, maxChars)
	lineH := 14.0
	boxH := 10.0 + float64(len(lines))*lineH
	d.ensureSpace(boxH + 8)
	boxY := d.y - boxH + 10
	fmt.Fprintf(d.cur, "0.93 0.95 1.00 rg %.2f %.2f %.2f %.2f re f\n", marginX, boxY, pageWidth-2*marginX, boxH)
	fmt.Fprintf(d.cur, "0.31 0.36 0.85 rg %.2f %.2f 3 %.2f re f\n", marginX, boxY, boxH)
	curY := boxY + boxH - 14.0
	for _, line := range lines {
		d.drawText(marginX+10, curY, 10, true, "0.18 0.25 0.55", line)
		curY -= lineH
	}
	d.y = boxY - 10
}

func (d *Doc) KeyValue(label, value string) {
	if strings.TrimSpace(value) == "" {
		value = "-"
	}
	d.WrappedLine(label+": "+value, 9, false, "0.15 0.20 0.28", 0)
}

func (d *Doc) Bullet(text string) {
	d.WrappedLine("- "+text, 8.5, false, "0.22 0.27 0.36", 10)
}

func (d *Doc) Subheading(text string) {
	d.ensureSpace(16)
	d.drawText(marginX, d.y, 9, true, "0.12 0.16 0.25", text)
	d.y -= 13
}

func (d *Doc) WrappedLine(text string, fontSize float64, bold bool, rgb string, indent float64) {
	maxChars := int((pageWidth - 2*marginX - indent) / (fontSize * 0.52))
	if maxChars < 24 {
		maxChars = 24
	}
	lines := wrapText(text, maxChars)
	lineH := fontSize + 3.5
	for _, line := range lines {
		d.ensureSpace(lineH + 2)
		d.drawText(marginX+indent, d.y, fontSize, bold, rgb, line)
		d.y -= lineH
	}
}

func (d *Doc) Spacer(h float64) {
	d.y -= h
	if d.y < bottomY {
		d.AddPage()
	}
}

func (d *Doc) Divider() {
	d.ensureSpace(10)
	fmt.Fprintf(d.cur, "0.86 0.89 0.93 RG 0.5 w %.2f %.2f m %.2f %.2f l S\n", marginX, d.y, pageWidth-marginX, d.y)
	d.y -= 10
}

func (d *Doc) drawText(x, y, size float64, bold bool, rgb, text string) {
	font := "/F1"
	if bold {
		font = "/F2"
	}
	encoded := escapePDFWinAnsi(text)
	fmt.Fprintf(d.cur, "BT %s rg %s %.1f Tf %.2f %.2f Td (%s) Tj ET\n", rgb, font, size, x, y, encoded)
}

// Bytes finaliza o PDF 1.4 com paginação no rodapé e tabela xref.
func (d *Doc) Bytes() []byte {
	totalPages := len(d.pages)
	for i := range d.pages {
		p := &d.pages[i]
		fmt.Fprintf(p, "0.88 0.90 0.94 RG 0.5 w %.2f 42 m %.2f 42 l S\n", marginX, pageWidth-marginX)
		left := escapePDFWinAnsi(d.footerLeft)
		right := escapePDFWinAnsi(fmt.Sprintf("Página %d de %d", i+1, totalPages))
		fmt.Fprintf(p, "BT 0.45 0.50 0.58 rg /F1 8 Tf %.2f 28 Td (%s) Tj ET\n", marginX, left)
		fmt.Fprintf(p, "BT 0.45 0.50 0.58 rg /F1 8 Tf %.2f 28 Td (%s) Tj ET\n", pageWidth-marginX-64, right)
	}

	// Objetos:
	// 1: Catalog
	// 2: Pages
	// 3: Font F1 (Helvetica + WinAnsiEncoding)
	// 4: Font F2 (Helvetica-Bold + WinAnsiEncoding)
	// Para cada página i (0..N-1):
	//   pageObjID = 5 + i*2
	//   contentObjID = 6 + i*2
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")

	totalObjs := 4 + totalPages*2
	offsets := make([]int, totalObjs+1)

	writeObj := func(id int, body string) {
		offsets[id] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", id, body)
	}

	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>")

	var kids strings.Builder
	for i := 0; i < totalPages; i++ {
		fmt.Fprintf(&kids, "%d 0 R ", 5+i*2)
	}
	writeObj(2, fmt.Sprintf("<< /Type /Pages /Kids [ %s] /Count %d >>", kids.String(), totalPages))
	writeObj(3, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	writeObj(4, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")

	for i := 0; i < totalPages; i++ {
		pageID := 5 + i*2
		contentID := 6 + i*2
		writeObj(pageID, fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.0f %.0f] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>",
			pageWidth, pageHeight, contentID,
		))
		stream := d.pages[i].Bytes()
		offsets[contentID] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n<< /Length %d >>\nstream\n", contentID, len(stream))
		out.Write(stream)
		out.WriteString("\nendstream\nendobj\n")
	}

	xrefOffset := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", totalObjs+1)
	for id := 1; id <= totalObjs; id++ {
		fmt.Fprintf(&out, "%010d 00000 n \n", offsets[id])
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", totalObjs+1, xrefOffset)

	return out.Bytes()
}

func wrapText(text string, maxChars int) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	paragraphs := strings.Split(text, "\n")
	var out []string
	for _, para := range paragraphs {
		words := strings.Fields(para)
		if len(words) == 0 {
			continue
		}
		var expanded []string
		for _, w := range words {
			runes := []rune(w)
			for len(runes) > maxChars {
				expanded = append(expanded, string(runes[:maxChars]))
				runes = runes[maxChars:]
			}
			if len(runes) > 0 {
				expanded = append(expanded, string(runes))
			}
		}
		line := expanded[0]
		for _, w := range expanded[1:] {
			if len([]rune(line))+1+len([]rune(w)) > maxChars {
				out = append(out, line)
				line = w
			} else {
				line += " " + w
			}
		}
		if line != "" {
			out = append(out, line)
		}
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

// escapePDFWinAnsi converte UTF-8 para bytes WinAnsi (CP1252) escapando (), \ e octais.
func escapePDFWinAnsi(s string) string {
	var b strings.Builder
	for _, r := range s {
		var code byte
		switch {
		case r == '\n' || r == '\r' || r == '\t':
			code = ' '
		case r >= 32 && r <= 126:
			code = byte(r)
		case r >= 160 && r <= 255:
			code = byte(r)
		case r == '–' || r == '—':
			code = '-'
		case r == '“' || r == '”':
			code = '"'
		case r == '‘' || r == '’':
			code = '\''
		case r == '•' || r == '·':
			code = 0xB7
		case r == '€':
			code = 0x80
		default:
			code = '?'
		}

		switch code {
		case '\\', '(', ')':
			b.WriteByte('\\')
			b.WriteByte(code)
		default:
			if code < 32 || code > 126 {
				fmt.Fprintf(&b, "\\%03o", code)
			} else {
				b.WriteByte(code)
			}
		}
	}
	return b.String()
}
