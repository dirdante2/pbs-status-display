# PBS-GERAETETEST-V1
# Install with start.py. The original main.py stays on the board as a backup.
import os
import machine
import math
import time
import framebuf
from machine import Pin, SPI, PWM, WDT

wd = WDT(timeout=8000)
buzz = Pin(1, Pin.OUT, value=0)
led = PWM(Pin(0), freq=1000, duty_u16=0)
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
# Der Dienst setzt hier beim Aufspielen die gewaehlte Sprache ein.
LANG = "de"
EN = {
    "Ausrichtung": "Orientation", "Graustufen": "Gray levels", "Pixelraster": "Pixel grid", "Schwarzbild": "Black image",
    "Taster GP2": "Button GP2", "Summer GP1": "Buzzer GP1", "aus": "off", "bei Druck": "when pressed",
    "pulsierend": "pulsing", "schnell blinkend": "blinking fast", "Doppelblitz": "double flash",
    "LINKS       OBEN       RECHTS": "LEFT         TOP        RIGHT", "Kurz: weiter   2 s: Ende": "Short: next    2 s: end",
    "UNTEN": "BOTTOM", "Gleich 6 s ganz dunkel": "Next: 6 s fully dark", "GEDRUECKT": "PRESSED",
    "Bitte kurz druecken": "Press briefly", "Druecke hier: %d": "Presses here: %d",
    "Simulation: 4 s pro Puls": "Simulation: 4 s per pulse", "150 ms an / 150 ms aus": "150 ms on / 150 ms off",
    "Naechste Seite: 1 s Ton": "Next page: 1 s tone", "SUMMER AN": "BUZZER ON", "SUMMER AUS": "BUZZER OFF",
    "Weiter mit Seite 1": "Continues with page 1",
}


def tr(s):
    return EN.get(s, s) if LANG == "en" else s


pages = (
    ("Ausrichtung", "100 %"),
    ("Graustufen", "10 %"),
    ("Pixelraster", "50 %"),
    ("Schwarzbild", "aus"),
    ("Taster GP2", "bei Druck"),
    ("Backup", "pulsierend"),
    ("Alarm", "schnell blinkend"),
    ("Summer GP1", "Doppelblitz"),
)
PERIOD = 8000


def brightness(i, t, pressed):
    if i < 4:
        return (1, .1, .5, 0)[i]
    if i == 4:
        return int(pressed)
    if i == 5:
        return ((1 - math.cos(2 * math.pi * t / 4000)) / 2) ** 2
    if i == 6:
        return int(t % 300 < 150)
    return int(t % 1200 < 120 or 240 <= t % 1200 < 360)


def show(i, t, pressed, count):
    name, light = pages[i]
    fb.fill(0)
    fb.text("PBS TEST   %d/8   %s" % (i + 1, tr(name)), 4, 2, 15)
    fb.hline(0, 12, 256, 5)
    fb.text("LED: " + tr(light), 5, 17, 12)
    if i == 0:
        fb.rect(0, 0, 256, 64, 15)
        fb.text(tr("LINKS       OBEN       RECHTS"), 9, 30, 15)
        fb.text(tr("Kurz: weiter   2 s: Ende"), 9, 43, 12)
        fb.text(tr("UNTEN"), 108, 54, 15)
    elif i == 1:
        for x in range(16):
            fb.fill_rect(x * 16, 29, 16, 22, x)
        fb.text("0                          15", 4, 54, 15)
    elif i == 2:
        for y in range(28, 64, 4):
            for x in range((y // 4 % 2) * 4, 256, 8):
                fb.fill_rect(x, y, 4, 4, 15)
    elif i == 3:
        if t >= 2000:
            fb.fill(0)
        else:
            fb.text(tr("Gleich 6 s ganz dunkel"), 5, 36, 15)
    elif i == 4:
        fb.text(tr("GEDRUECKT" if pressed else "Bitte kurz druecken"), 5, 32, 15)
        fb.text(tr("Druecke hier: %d") % count, 5, 46, 12)
    elif i == 5:
        fb.text(tr("Simulation: 4 s pro Puls"), 5, 33, 15)
        fb.rect(5, 46, 246, 10, 7)
        fb.fill_rect(7, 48, int(242 * brightness(i, t, False)), 6, 15)
    elif i == 6:
        fb.text(tr("150 ms an / 150 ms aus"), 5, 33, 15)
        fb.text(tr("Naechste Seite: 1 s Ton"), 5, 47, 12)
    else:
        fb.text(tr("SUMMER AN" if t < 1000 else "SUMMER AUS"), 5, 33, 15)
        fb.text(tr("Weiter mit Seite 1"), 5, 47, 12)
    for y in range(64):
        send(bytes((176, y, 16, 0)))
        send(memoryview(buf)[128*y:128*y+128], 1)
    send(b'\xaf')


def run():
    start = changed = time.ticks_ms()
    raw = stable = key()
    down = start if not stable else None
    i = count = 0
    prev = None
    while True:
        wd.feed()
        now = time.ticks_ms()
        t = time.ticks_diff(now, start)
        advance = False
        sample = key()
        if raw != sample:
            raw, changed = sample, now
        if raw != stable and time.ticks_diff(now, changed) >= 35:
            stable = raw
            if not stable:
                down = now
                if i == 4:
                    count += 1
            else:
                down = None
                advance = i != 4
        if down is not None and time.ticks_diff(now, down) >= 2000:
            break
        if advance or (t >= PERIOD and stable):
            buzz(0)
            i = (i + 1) % len(pages)
            start = now
            continue
        buzz(int(i == 7 and t < 1000))
        led.duty_u16(int(65535 * brightness(i, t, not stable)))
        state = (i, stable, t // 100 if i == 5 else t >= 2000 if i == 3 else t >= 1000 if i == 7 else 0)
        if state != prev:
            show(i, t, not stable, count)
            if prev is None or prev[0] != i or prev[1] != stable or i == 7:
                print(i+1, pages[i][0], "PWM", led.duty_u16(), "GP2", stable, "GP1", buzz())
            prev = state
        time.sleep_ms(10)

    print("Tastendruecke auf Seite 5:", count)


try:
    run()
finally:
    buzz(0)
    led.duty_u16(0)
    send(b'\xae')


# Only a deliberate long press reaches this point. A power cycle repeats the test.
def restore():
    with open("main.py", "rb") as f:
        if f.readline().strip() != b"# PBS-GERAETETEST-V1":
            raise RuntimeError("Unexpected main.py")
    if "pbs_main.bak" in os.listdir():
        os.rename("pbs_main.bak", "main.py")
    else:
        os.remove("main.py")
    os.sync()


restore()
machine.reset()
