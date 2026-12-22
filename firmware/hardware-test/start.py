"""Install the autonomous hardware test on one MicroPython RP2040."""
import hashlib
import subprocess
import sys
from pathlib import Path
from serial.tools.list_ports import comports

test = Path(__file__).with_name("geraetetest.py")
payload = test.read_bytes()
compile(payload, "geraetetest.py", "exec")
boards = [p for p in comports() if (p.vid, p.pid) == (0x2E8A, 0x0005)]
if len(boards) != 1:
    sys.exit("Genau ein MicroPython-Board verbinden. Gefunden: %d" % len(boards))
board = boards[0]
print("Installiere Dauertest auf", board.device, board.serial_number, flush=True)

prepare = """
import os, hashlib
names = os.listdir()
marker = b'# PBS-GERAETETEST-V1'
def read_file(path):
    with open(path, 'rb') as f:
        return f.read()
old = read_file('main.py') if 'main.py' in names else None
active = old is not None and old.split(b'\\n', 1)[0].strip() == marker
if 'pbs_test.tmp' in names or ('pbs_main.bak' in names and not active):
    raise RuntimeError('Testdateien vorhanden. Sicherung pruefen.')
"""
install = """
data = read_file('pbs_test.tmp')
if hashlib.sha256(data).digest() != %r:
    raise RuntimeError('USB transfer mismatch')
compile(data, 'main.py', 'exec')
if old is not None and not active:
    with open('pbs_main.bak', 'wb') as f:
        f.write(old)
    os.sync()
    if read_file('pbs_main.bak') != old:
        raise RuntimeError('Backup mismatch')
os.rename('pbs_test.tmp', 'main.py')
os.sync()
if read_file('main.py') != data:
    raise RuntimeError('Installation mismatch')
""" % hashlib.sha256(payload).digest()

result = subprocess.run([sys.executable, "-m", "mpremote", "connect", board.device,
                         "exec", prepare, "+", "fs", "cp", str(test), ":pbs_test.tmp",
                         "+", "exec", install, "+", "reset"])
if result.returncode:
    sys.exit(result.returncode)
print("Dauertest installiert. USB-Datenverbindung kann getrennt werden.")
print("Seite 8: Summer 1 s. Beenden: externen Taster 2 s halten.")
