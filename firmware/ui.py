# Bedienlogik des Frontdisplays. Gleiche Logik in ../service/ui.go (virtuelles Display).
# Kurz drücken: nächste Seite (im Untermenü nächste Unterseite). Lang (1 s): Untermenü rein/raus.
# Im Alarm: 1. Druck anzeigen, 2. Druck quittieren. Display geht nur per Zeitablauf aus.
import math

WIDTH = 32
LOST = "USB / Host"
# Texte je Sprache, gleich in ../service/lang.go
TEXT = {
    "de": ("1: Anzeigen", "2: Quittieren", "Keine Verbindung"),
    "en": ("1: Show", "2: Acknowledge", "No connection"),
}
# Symbole der Kopfzeile als Steuerzeichen 1-4: Backup, Verify, Sync, Alarm. 8x8, je Zeile ein Byte, gleich in
# ../service/web/js/display.js
ICONS = ("101054381082fe00", "0002068cd8702000", "08fc0800207e2000", "10387c7c7cfe1000")
JOBS = "bvs"  # Kennbuchstaben im Paket, Reihenfolge wie ICONS
BELL = "\x04"
BEEP = 600000  # so lange piept der Verbindungsalarm höchstens
GRACE = 300000  # nach Start bzw. Host-Neustart 5 min bis zur ersten Verbindungsprüfung


class UI:
    def __init__(self):
        self.page = 0
        self.sub = -1
        self.until = self.sound = 0
        self.active = set()
        self.pending = set()
        self.armed = False
        self.idle = 60000
        self.duration = 60000
        self.held = False
        self.since = 0  # Beginn des Verbindungsalarms
        self.lang = "de"
        self.jobs = ""  # laufende Arten, Buchstaben aus JOBS

    def fit(self, counts):
        self.page %= len(counts)
        if self.sub >= counts[self.page]:
            self.sub = counts[self.page] - 1

    def update(self, now, alarms, lost=False):
        if lost:
            # Host weg: nur der Verbindungsalarm zählt. Nicht Quittiertes meldet sich neu, wenn wieder Daten kommen und
            # die Ursache noch besteht; Quittiertes bleibt quittiert.
            if LOST not in self.active:
                self.active -= self.pending
                self.pending.clear()
            alarms = self.active | {LOST}
        current = set(alarms)
        new = current - self.active
        self.active = current
        if new:
            self.pending.update(new)
            self.armed = self.held = False  # der Ton gehört jetzt dem neuen Alarm
            self.sound = self.until = now + self.duration
        if now >= self.until:
            self.armed = False

    def hold(self, now, lost):
        # Verbindungsalarm: Summer bleibt an, bis quittiert oder Daten wieder da sind, höchstens BEEP; Anzeige geht per Zeitablauf aus
        if lost and LOST in self.pending:
            if not self.held:
                self.held, self.since = True, now
            if now - self.since < BEEP:
                self.sound = max(self.sound, now + 500)
        elif self.held:
            self.held = False
            self.sound = min(self.sound, now)

    def off(self, now):
        # Host geordnet beendet: Ruhe, nur "Keine Verbindung" zeigen. Nicht Quittiertes meldet sich nach dem
        # Start neu, falls die Ursache noch besteht; Quittiertes bleibt quittiert.
        self.active -= self.pending
        self.pending.clear()
        self.armed = self.held = False
        self.sound = now
        self.until = now + self.idle

    def press(self, now, counts, long=False):
        if self.pending:
            if long:
                return
            if self.armed and now < self.until:
                self.pending.clear()
                self.sound = now
                self.armed = False
                self.page, self.sub = 0, -1
            else:
                self.armed = True
                self.until = now + self.duration
                return
        elif now >= self.until:
            self.page, self.sub = 0, -1
        elif long:
            if self.sub >= 0:
                self.sub = -1
            elif counts[self.page]:
                self.sub = 0
        elif self.sub >= 0:
            self.sub = (self.sub + 1) % counts[self.page]
        else:
            self.page = (self.page + 1) % len(counts)
        self.until = now + self.idle

    def state(self, now):
        return dict(display=now < self.until, buzzer=now < self.sound,
                    blink=bool(self.pending), confirm=self.armed,
                    page=-1 if self.pending else self.page, sub=self.sub,
                    pending=sorted(self.pending))

    def head(self, title, pos, lost=False):
        # rechts: laufende Jobs (nicht bei veralteten Daten), Glocke mit Alarmanzahl, Position
        n = len((self.pending | self.active) & {LOST} if lost else self.pending | self.active)
        jobs = "" if lost else "".join(chr(i+1) for i, k in enumerate(JOBS) if k in self.jobs)
        right = " ".join(x for x in (jobs, BELL + str(n) if n else "", pos) if x)
        title = title[:WIDTH - len(right) - 1]
        return title + " " * (WIDTH - len(title) - len(right)) + right

    def lines(self, now, elapsed, menus, lost):
        # Kopfzeile + 3 Zeilen; None = Anzeige aus. menus: [[titel, z1, z2, z3, [[titel, z1, z2, z3], ...]], ...]
        if now >= self.until:
            return None
        text = TEXT.get(self.lang, TEXT["de"])
        if self.pending:
            issues = sorted(self.pending)
            pos = (now//4000) % len(issues)
            name = issues[pos]
            start = min(max(0, len(name)-WIDTH), (elapsed % 4000)//250 * max(1, (len(name)-1)//(WIDTH-1)))
            return [self.head("ALARM", "%d/%d" % (pos+1, len(issues)), lost), name[start:start+WIDTH], "",
                    text[1] if self.armed else text[0]]
        if lost:
            return [self.head("PBS OFFLINE", "", True), text[2], "", ""]
        m = menus[self.page]
        subs = m[4]
        if self.sub >= 0:
            p = subs[self.sub]
            return big(self.head(p[0], "%d>%d/%d" % (self.page+1, self.sub+1, len(subs))), p)
        return big(self.head(m[0] + (" >" if subs else ""), "%d/%d" % (self.page+1, len(menus))), m)


def big(head, p):
    # Seite mit nur einem kurzen Wort (z. B. "OK") wird groß gezeichnet; Kennzeichen: nur 2 Zeilen
    if p[1] and len(p[1]) <= 8 and not p[2] and not p[3]:
        return [head, p[1]]
    return [head, p[1], p[2], p[3]]


FIND = 10000  # so lange blinkt der Knopf, wenn die Webseite das Display sucht


START = 60000  # nach dem Einschalten: Anzeige an, Knopf leuchtet rot
TUNE = ((0, 120), (240, 360), (480, 900))  # kurz, kurz, lang; der aktive Summer kennt nur eine Tonhöhe


def start_tone(now):
    return any(a <= now < b for a, b in TUNE)


def led_level(now, alarm, busy, find=False, start=False):
    # Suche blinkt langsam (500 ms an/aus) und geht vor, damit sie sich vom Alarm unterscheidet.
    # Alarm blinkt schnell rot (150 ms an/aus), laufendes Backup pulsiert weich (4 s Periode), sonst aus
    if find:
        return 1.0 if now % 1000 < 500 else 0.0
    if alarm:
        return 1.0 if now % 300 < 150 else 0.0
    if start:
        return 1.0
    if busy:
        v = (1 - math.cos(2 * math.pi * (now % 4000) / 4000)) / 2
        return v * v
    return 0.0
