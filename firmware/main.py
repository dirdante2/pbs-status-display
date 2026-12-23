# MicroPython, RP2040 Zero
import sys, time, select, json, framebuf
from machine import Pin, SPI, WDT, PWM
from ui import UI, led_level, LOST, GRACE

# Firmware-Version, unabhängig von der App-Version. Bei jeder Änderung an main.py oder ui.py erhöhen.
VERSION = "1.2.0"


led = PWM(Pin(0))
led.freq(1000)
led.duty_u16(0)
buzz = Pin(1, Pin.OUT, value=0)
key = Pin(2, Pin.IN, Pin.PULL_UP)
rst = Pin(3, Pin.OUT, value=0)
dc = Pin(4, Pin.OUT, value=0)
cs = Pin(5, Pin.OUT, value=1)
spi = SPI(0, baudrate=4000000, sck=Pin(6), mosi=Pin(7), miso=None)
time.sleep_ms(20)
rst(1)
time.sleep_ms(50)

def send(data, mode=0):
    dc(mode)
    cs(0)
    spi.write(data)
    cs(1)

# SH1122: 180 Grad, Startzeile 32 gegen vertikalen Bildversatz.
send(bytes.fromhex("aea1c8608170a83fad81d550d300d922db35dc3530a4a6"))
buf = bytearray(8192)
fb = framebuf.FrameBuffer(buf, 256, 64, framebuf.GS4_HMSB)
row = framebuf.FrameBuffer(bytearray(256), 256, 8, framebuf.MONO_HLSB)
def draw(lines):
    # Kopfzeile 8x8 (gedimmt), darunter 3 Zeilen 8x16 (Schrift senkrecht verdoppelt), je 32 Zeichen
    fb.fill(0)
    fb.text(lines[0][:32], 0, 0, 9)
    fb.hline(0, 9, 256, 3)
    if len(lines) == 2:
        # großes Wort: 8x8-Schrift 4fach, mittig
        word = lines[1][:8]
        row.fill(0)
        row.text(word, 0, 0, 1)
        left = (256 - 32*len(word)) // 2
        for y in range(8):
            for x in range(8*len(word)):
                if row.pixel(x, y):
                    fb.fill_rect(left+x*4, 21+y*4, 4, 4, 15)
        lines = ()
    for i, line in enumerate(lines[1:4]):
        if not line:
            continue
        row.fill(0)
        row.text(line[:32], 0, 0, 1)
        top = 12 + i*17
        for y in range(8):
            for x in range(8*len(line[:32])):
                if row.pixel(x, y):
                    fb.fill_rect(x, top+y*2, 1, 2, 15)
    for y in range(64):
        send(bytes((176, y, 16, 0)))
        send(memoryview(buf)[128*y:128*y+128], 1)
    send(b'\xaf')

def valid_page(p, n):
    return isinstance(p, list) and len(p) == n and all(isinstance(s, str) for s in p[:4])

def valid_menu(menu):
    return (isinstance(menu, list) and menu and all(
        valid_page(m, 5) and isinstance(m[4], list) and all(valid_page(x, 4) for x in m[4]) for m in menu))

# Enable only on a test board. Normal firmware needs no demo_data.py.
DEMO = False
if DEMO:
    from demo_data import snapshot
    next_sample = 0

poll = select.poll()
poll.register(sys.stdin, select.POLLIN)
ui = UI()
ui.idle = 60000
ui.duration = 60000
if DEMO:
    ui.page = 1
    ui.until = ui.idle
menus = [["PBS", "Warte auf Host", "Waiting for host", "", []]]

def report(now):
    s = ui.state(now)
    s["version"] = VERSION
    # Webseite: Fernbedienung möglich, gezeigte Zeilen (None = Anzeige aus)
    s["remote"] = True
    s["lines"] = ui.lines(now, now, menus, lost)
    print(json.dumps(s))

counts = [0]
alarms = []
busy = lost = False
last = elapsed = 0
grace = GRACE  # erste Prüfung erst 5 min nach Start
timeout = 20000
raw = stable = 1
changed = down = 0
packet = bytearray()
shown = None
tick = time.ticks_ms()
wd = WDT(timeout=8000)
while True:
    t = time.ticks_ms()
    elapsed += time.ticks_diff(t, tick)
    tick = t
    now = elapsed
    if DEMO and now >= next_sample:
        menus, busy = snapshot(now)
        counts = [len(m[4]) for m in menus]
        next_sample = now + 2000
    for _ in range(256):
        if not poll.poll(0):
            break
        c = sys.stdin.read(1)
        if c == '\n':
            try:
                data = json.loads(packet.decode())
                if data == "?":
                    # Abfrage der Version, z. B. direkt nach dem Verbinden
                    report(now)
                    raise ValueError
                if DEMO:
                    if data == "demo":
                        print(json.dumps([ui.state(now), menus[1][:4], busy]))
                    raise ValueError
                if data == "bye":
                    # Host fährt geordnet herunter: 5 min Schonfrist statt Alarm
                    grace = now + GRACE
                    raise ValueError
                if data in ("short", "long"):
                    # Knopf auf der Webseite
                    ui.press(now, counts, data == "long")
                    report(now)
                    raise ValueError
                p, a, idle, duration, limit = data[:5]
                if (valid_menu(p)
                        and isinstance(a, list) and all(isinstance(s, str) for s in a)
                        and 1 <= idle <= 3600 and 1 <= duration <= 600 and 6 <= limit <= 600):
                    menus, alarms = p, a
                    busy = len(data) > 5 and data[5] == 1
                    counts = [len(m[4]) for m in menus]
                    if len(data) > 6:
                        ui.lang = data[6]
                    ui.idle, ui.duration, timeout = idle*1000, duration*1000, limit*1000
                    last = now
                    ui.fit(counts)
                    ui.update(now, alarms)
                    report(now)
            except (ValueError, TypeError, KeyError):
                pass
            packet = bytearray()
        elif len(packet) < 8192:
            if c:
                packet.append(ord(c))
    lost = not DEMO and now >= grace and now-last >= timeout
    ui.update(now, alarms + ([LOST] if lost else []))
    ui.hold(now, lost)
    if raw != key():
        raw = key()
        changed = elapsed
    if raw != stable and elapsed-changed >= 35:
        stable = raw
        if not stable:
            down = elapsed
        elif down is not None:
            ui.press(now, counts)
    if not stable and down is not None and elapsed-down >= 1000:
        ui.press(now, counts, True)
        down = None
    buzz(now < ui.sound)
    led.duty_u16(int(65535 * led_level(elapsed, bool(ui.pending), busy and not lost)))
    lines = ui.lines(now, elapsed, menus, lost)
    if shown != lines:
        if lines:
            draw(lines)
        else:
            send(b'\xae')
        shown = lines
    wd.feed()
    time.sleep_ms(10)


