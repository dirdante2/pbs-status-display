"""Simulated PBS snapshots for a standalone RP2040. No host access."""
import random


def pick(lo, hi):
    return lo + random.getrandbits(16) % (hi - lo + 1)


def page(title, a, b="", c=""):
    return ["DEMO " + title, a, b, c]


def menu(title, a, b="", c="", sub=None):
    return page(title, a, b, c) + [sub or []]


def snapshot(ms):
    sec = ms // 1000
    busy = sec % 90 < 60
    cpu = pick(18, 68) if busy else pick(3, 11)
    temp = 35 + cpu // 3 + pick(0, 3)
    ram = pick(38, 46)
    power = 3 + cpu // 4
    watts = power + pick(30, 36)
    rx = pick(350, 880) if busy else pick(1, 8)
    tx = pick(2, 20)
    disks = [pick(34, 39), pick(35, 40), pick(40, 45)]
    uptime = "23d %02dh %02dm" % ((sec // 3600) % 24, (sec // 60) % 60)
    pct = 61.3 + (sec % 300) / 1000
    scan = "Scrub %.1f%%" % ((sec % 1000) / 10)
    ip = "IPv4 192.0.2.10"
    return [
        menu("ALARME", "OK"),
        menu("UEBERSICHT", "CPU %d%%  %dC" % (cpu, temp),
             "RAM %d%% von 31G  35C  ARC 11.6G" % ram,
             "Server %dW  CPU %dW" % (watts, power), [
                 page("CPU", "Last %d%%" % cpu, "Temperatur %dC" % temp,
                      "Paket-Leistung %dW" % power),
                 page("STROM", "Server %d W (Shelly)" % watts,
                      "Energie 81.2 kWh  231 V", "CPU-Paket %dW" % power),
                 page("ARBEITSSPEICHER", "RAM %d%%: %.1f GiB von 31.3 GiB" % (ram, ram * 0.313),
                      "ZFS-ARC 11.6 GiB, max 15.6 GiB", "Temperatur 35C"),
                 page("HOST", ip, "Laufzeit " + uptime)]),
        menu("SPEICHER", "2 Stores, max %.1f%%  / 18%%" % pct,
             "ZFS 1 Pool ok", "tank " + scan, [
                 page("SYSTEM /", "18.4% belegt", "48.2 GiB frei"),
                 page("STORE backup", "%.1f%% belegt" % pct, "%.2f TiB frei" % ((100-pct)*.109)),
                 page("STORE offsite", "37.9% belegt", "2.30 TiB frei"),
                 page("ZFS tank 58%", "ONLINE  L 140  S %d MB/s" % (rx // 8),
                      "Fehler Lese 0 Schr 0 Pruef 0", scan)]),
        menu("BACKUPS", "Aktiv %d  OK %d" % (int(busy), 14 + (sec + 30) // 90),
             "Fehler 0 (Backup+Verify)"),
        menu("DATENTRAEGER", "3 Disks, SMART OK 3", "max. Temperatur %dC" % max(disks),
             sub=[page("DISK", name, "SMART OK", "Temperatur %dC" % t)
                  for name, t in zip(("HDD 8TB SN0001", "HDD 8TB SN0002", "NVMe 500GB SN0003"), disks)]),
        menu("NETZ GESAMT", ip, "IN  %d Mb/s" % rx, "OUT %d Mb/s" % tx, [
            page("enp1s0", "2.5 Gbit/s  bond0", "IN %d  OUT %d Mb/s" % (rx, tx), "Temperatur 52C"),
            page("enp1s0 SEIT START", "IN  1.84 TiB", "OUT 212.6 GiB", "seit " + uptime),
            page("enp2s0", "1 Gbit/s  bond0", "IN 0  OUT 0 Mb/s", "Temperatur 49C"),
            page("enp2s0 SEIT START", "IN  312.0 MiB", "OUT 4.0 MiB", "seit " + uptime)])
    ], busy
