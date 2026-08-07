from pathlib import Path
p = Path.home() / 'Downloads' / '1st8digits.txt'
p.write_text('\n'.join(f'{i:08d}' for i in range (0,10**7)))
