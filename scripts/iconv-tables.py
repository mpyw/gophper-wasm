#!/usr/bin/env python3
"""Write compat/gophper_iconv_tables.h: the single-byte encodings and JIS X 0212,
which musl's iconv lacks, from Python's codecs. Run it by hand after a change of the list."""
import pathlib
import re

CODECS = {
    "cp720": ["ibm720"], "cp737": ["ibm737"], "cp775": ["ibm775"], "cp852": ["ibm852"],
    "cp855": ["ibm855"], "cp857": ["ibm857"], "cp860": ["ibm860"], "cp861": ["ibm861"],
    "cp862": ["ibm862"], "cp863": ["ibm863"], "cp864": ["ibm864"], "cp865": ["ibm865"],
    "cp869": ["ibm869"], "cp874": ["windows874"], "hp_roman8": ["roman8", "r8"],
    "mac_roman": ["mac", "macintosh", "cp10000"],
    "mac_latin2": ["maccentraleurope", "cp10029"],
    "mac_cyrillic": ["macukraine", "cp10007", "cp10017"],
    "mac_greek": ["cp10006"], "mac_turkish": ["cp10081"], "mac_iceland": ["cp10079"],
    "mac_croatian": ["cp10082"], "mac_romanian": ["macromania", "cp10010"],
}

out = ["/* GOPHPER: made by scripts/iconv-tables.py from Python's codecs. The names are",
       " * in lower case without punctuation. A 0 is a byte that means nothing. */",
       "static const struct { const char *names; uint16_t high[128]; } gophper_iconv_tables[] = {"]
for codec, names in CODECS.items():
    # The lower half is ASCII in all of them (cp864 has an Arabic percent sign).
    high = []
    for b in range(128, 256):
        try:
            high.append(ord(bytes([b]).decode(codec)))
        except UnicodeDecodeError:
            high.append(0)
    names = [re.sub(r"[^a-z0-9]", "", codec)] + names
    out.append('\t{"%s\\0", {' % "\\0".join(names))
    for i in range(0, 128, 12):
        out.append("\t\t" + " ".join("0x%04x," % c for c in high[i:i + 12]))
    out.append("\t}},")
out.append("};")

# The three-byte characters of EUC-JP, 8F A1 A1 to 8F FE FE.
out.append("static const uint16_t gophper_iconv_jisx0212[94 * 94] = {")
jis = []
for row in range(0xA1, 0xFF):
    for cell in range(0xA1, 0xFF):
        try:
            jis.append(ord(bytes([0x8F, row, cell]).decode("euc_jp")))
        except UnicodeDecodeError:
            jis.append(0)
for i in range(0, len(jis), 16):
    out.append("\t" + ",".join("%#x" % c if c else "0" for c in jis[i:i + 16]) + ",")
out.append("};")
path = pathlib.Path(__file__).parent.parent / "compat" / "gophper_iconv_tables.h"
path.write_text("\n".join(out) + "\n")
