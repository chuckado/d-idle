#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""prnext5: who might set bit 0x20 of an item creation record's +0x80 (the staff-mod percent-add flag read at 0x5c12af)?
Finds every `call FUN_00558d90` (E8 rel32) in game.exe's .text and disassembles the 400 bytes before it, printing the
instructions that carry the immediate 0x20 or touch a [.. + 0x80] slot. A reading aid, not a proof: a hit is read by hand."""
import struct
import sys
import capstone
import pefile

pe = pefile.PE(sys.argv[1])
text = next(s for s in pe.sections if s.Name.startswith(b".text"))
base = pe.OPTIONAL_HEADER.ImageBase + text.VirtualAddress
code = text.get_data()
md = capstone.Cs(capstone.CS_ARCH_X86, capstone.CS_MODE_32)
target = int(sys.argv[2], 0) if len(sys.argv) > 2 else 0x558d90
for off in range(len(code) - 5):
    if code[off] == 0xE8 and base + off + 5 + struct.unpack_from("<i", code, off + 1)[0] == target:
        start = max(0, off - 400)
        ins = [x for x in md.disasm(code[start:off + 5], base + start)]
        hits = [f"{y.address:x} {y.mnemonic} {y.op_str}" for y in ins if y.op_str.endswith(", 0x20") or "0x80]" in y.op_str]
        print(f"call at {base + off:x}:", hits)
