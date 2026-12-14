# SPDX-License-Identifier: MIT
# Copyright (c) 2026 zombiedolphin
import struct
from pathlib import Path
p=Path('icon_windows_amd64.syso');b=bytearray(p.read_bytes());u=lambda o:struct.unpack_from('<I',b,o)[0];h=lambda o:struct.unpack_from('<H',b,o)[0]
ns=h(2);sym=u(8);ss=20+h(16)
for i in range(ns):
 s=ss+i*40
 if b[s:s+8].rstrip(b'\0')!=b'.rsrc':continue
 raw,rel=u(s+20),u(s+24)
 for j in range(h(s+32)):
  off,si,ty=struct.unpack_from('<IIH',b,rel+j*10); assert ty==3
  val=u(sym+si*18+8);struct.pack_into('<I',b,raw+off,val+u(raw+off))
p.write_bytes(b)
