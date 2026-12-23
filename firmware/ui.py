# Bedienlogik des Frontdisplays. Gleiche Logik in ../service/ui.go (virtuelles Display).
# Kurz drücken: nächste Seite (im Untermenü nächste Unterseite). Lang (1 s): Untermenü rein/raus.
# Im Alarm: 1. Druck anzeigen, 2. Druck quittieren. Display geht nur per Zeitablauf aus.
import math

WIDTH = 32
LOST = "USB / Host"
# Texte je Sprache, gleich in ../service/lang.go
TEXT = {
    "de": ("1: Anzeigen", "2: Quittieren", "Daten veraltet"),
    "en": ("1: Show", "2: Acknowledge", "Data outdated"),
}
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
        self.lang = "de"

    def fit(self, counts):
        self.page %= len(counts)
        if self.sub >= counts[self.page]:
            self.sub = counts[self.page] - 1

    def update(self, now, alarms):
        current = set(alarms)
        new = current - self.active
        self.active = current
        if new:
            self.pending.update(new)
            self.armed = False
            self.sound = self.until = now + self.duration
        if now >= self.until:
            self.armed = False

    def hold(self, now, lost):
        # Verbindungsalarm: Summer und Anzeige bleiben an, bis quittiert oder Daten wieder da sind
        if lost and LOST in self.pending:
            self.sound = max(self.sound, now + 500)
            self.until = max(self.until, now + 500)
            self.held = True
        elif self.held:
            self.held = False
            self.sound = min(self.sound, now)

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

    def head(self, title, pos):
        n = len(self.pending | self.active)
        right = pos + (" !%d" % n if n else "")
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
            return [self.head("ALARM", "%d/%d" % (pos+1, len(issues))), name[start:start+WIDTH], "",
                    text[1] if self.armed else text[0]]
        if lost:
            return [self.head("PBS OFFLINE", ""), text[2], "", ""]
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


def led_level(now, alarm, busy):
    # Alarm blinkt schnell rot (150 ms an/aus), laufendes Backup pulsiert weich (4 s Periode), sonst aus
    if alarm:
        return 1.0 if now % 300 < 150 else 0.0
    if busy:
        v = (1 - math.cos(2 * math.pi * (now % 4000) / 4000)) / 2
        return v * v
    return 0.0
