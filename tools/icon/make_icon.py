# SPDX-License-Identifier: MIT
# Copyright (c) 2026 zombiedolphin
import struct
from pathlib import Path
b=Path('AudibleDesktop.ico').read_bytes()
n=struct.unpack_from('<H',b,4)[0]
icons=[struct.unpack_from('<BBBBHHII',b,6+i*16) for i in range(n)]
group=struct.pack('<HHH',0,1,n)+b''.join(struct.pack('<BBBBHHIH',*v[:7],i+1) for i,v in enumerate(icons))
# Icon resource tree: RT_ICON (3), RT_GROUP_ICON (14). Each image has language 1033.
lines=['.section .rsrc,"dr"','base:','.long 0,0','.short 0,0,0,2','.long 3, (0x80000000 + icons-base)','.long 14, (0x80000000 + groups-base)','icons:','.long 0,0',f'.short 0,0,0,{n}']
for i in range(n): lines.append(f'.long {i+1},(0x80000000 + lang{i}-base)')
lines+=['groups:','.long 0,0','.short 0,0,0,1','.long 101,(0x80000000 + langgroup-base)']
for key in [str(i) for i in range(n)]+['group']:
 lines += [f'lang{key}:','.long 0,0','.short 0,0,0,1',f'.long 1033, entry{key}-base']
for key,payload in [(str(i),b[v[7]:v[7]+v[6]]) for i,v in enumerate(icons)]+[('group',group)]:
 Path(f'icon_{key}.bin').write_bytes(payload)
 lines += [f'entry{key}:',f'.rva payload{key}',f'.long {len(payload)},0,0']
for key in [str(i) for i in range(n)]+['group']:
 lines += ['.p2align 2',f'payload{key}:',f'.incbin "icon_{key}.bin"']
Path('icon.s').write_text('\n'.join(lines)+'\n')
