package metafile

import "github.com/shibukawa/bdf/converter/internal/codepage"

// decodeANSI decodes text of a GDI font charset, in its Windows code page.
func decodeANSI(b []byte, charset byte) string {
	var e *codepage.Encoding
	switch charset {
	case 128: // SHIFTJIS_CHARSET
		e = codepage.ShiftJIS
	case 129, 130: // HANGUL, JOHAB
		e = codepage.EUCKR // code page 949
	case 134: // GB2312
		e = codepage.GBK
	case 136: // CHINESEBIG5
		e = codepage.Big5
	case 161:
		e = cp1253
	case 162:
		e = cp1254
	case 177:
		e = cp1255
	case 178:
		e = cp1256
	case 186:
		e = cp1257
	case 204:
		e = cp1251
	case 238:
		e = cp1250
	case 2: // SYMBOL_CHARSET: the codes are the symbol font's
		r := make([]rune, len(b))
		for i, c := range b {
			r[i] = rune(c)
		}
		return string(r)
	default:
		e = codepage.Windows1252
	}
	return e.Decode(b)
}

var (
	cp1250 = codepage.SBCS("windows-1250")
	cp1251 = codepage.SBCS("windows-1251")
	cp1253 = codepage.SBCS("windows-1253")
	cp1254 = codepage.SBCS("windows-1254")
	cp1255 = codepage.SBCS("windows-1255")
	cp1256 = codepage.SBCS("windows-1256")
	cp1257 = codepage.SBCS("windows-1257")
)
