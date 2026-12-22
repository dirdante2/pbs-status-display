# PBS-Display am Gerät testen

Der Dauertest läuft eigenständig auf dem RP2040-Zero. Nach Seite 8 folgt wieder Seite 1. Auch nach RESET oder einer Stromunterbrechung startet der Test erneut. Währenddessen ist die normale PBS-Überwachung unterbrochen.

**Beenden**

Den externen Taster an GP2 zwei Sekunden gedrückt halten und loslassen. Die LED und der Summer gehen aus. Der Controller stellt seine vorherige main.py wieder her und startet neu. War nur MicroPython installiert, bleibt das Display danach dunkel und das Board ist bereit für die [Betriebsfirmware](../../docs/software.md#firmware).

## Installation

1. OLED, Taster und LED nach [Schaltplan](../../docs/wiring.md) anschließen. Den optionalen aktiven 3,3-V-Summer über die Treiberstufe an GP1 anschließen, alternativ einen 5-V-Summer [über TIP120](../../docs/wiring.md#alternative-tip120-at-5-v). Auf Seite 8 ertönt bei jedem Durchlauf ein Ton für eine Sekunde.
2. Auf einem neuen RP2040-Zero zuerst [MicroPython für den Pico](https://micropython.org/download/RPI_PICO/) installieren. Bei vorhandener Firmware PBS-Dienst und serielle Programme schließen. Nur das gewünschte MicroPython-Board über USB anschließen, ohne BOOT zu drücken.
3. Unter Windows im Ordner firmware/hardware-test **Geraetetest.cmd** doppelklicken. Auf die Meldung „Dauertest installiert“ warten. Das Fenster kann jetzt geschlossen werden. Für den Betrieb genügt eine USB-Stromversorgung.
4. Eine Runde dauert ohne Tastendruck etwa 64 Sekunden. Kurz drücken schaltet weiter. Auf Seite 5 zählt der Taster stattdessen die Betätigungen und die Seite wechselt automatisch nach acht Sekunden.
5. Nach dem Beenden bei vorhandener Firmware den PBS-Dienst wieder starten. Ohne Host kann nach fünf Minuten der reguläre Verbindungsalarm auslösen. Für einen erneuten Dauertest wieder Schritt 3 ausführen.

## Prüfliste

| Seite | OLED und Bedienung | Rote Taster-LED |
|---|---|---|
| 1 | Rahmen komplett, Schrift aufrecht, links und rechts stimmen | volle Helligkeit |
| 2 | 16 Stufen von Schwarz bis Weiß | 10 % PWM |
| 3 | Gleichmäßiges Schachbrett ohne Streifen | 50 % PWM |
| 4 | Nach 2 Sekunden für 6 Sekunden schwarz, auf helle Pixel achten | aus |
| 5 | Mehrmals kurz drücken. Zähler steigt je Druck um eins. Seite wechselt automatisch. | nur bei Druck an |
| 6 | Fortschrittsbalken folgt dem Helligkeitsverlauf | weich pulsierend, 4 Sekunden |
| 7 | Alarm mit Hinweis auf den folgenden Ton | 150 ms an, 150 ms aus |
| 8 | Aktiver Summer an GP1 für 1 Sekunde an, dann aus | Doppelblitz |

Die Werte im seriellen Protokoll zeigen die Ansteuerung. Sichtprüfung und Hörprobe gehören zur Abnahme. Ohne angeschlossenen Summer ist nur der Ausgang prüfbar.

## Auf einem anderen Rechner

Python 3 und mpremote installieren. Im Projektstamm ausführen:

    python -m pip install mpremote
    python firmware/hardware-test/start.py

Der Windows-Starter kann auch lokal bereitgestellte Python-Pakete im ignorierten Projektordner .cache/geraetetest verwenden.

## Sicherung

Der Installer prüft die Übertragung und sichert eine vorhandene main.py als pbs_main.bak direkt auf dem Board. ui.py bleibt unverändert. Die Testdatei nicht manuell als main.py kopieren, da sonst die Sicherung fehlt. Bei einem abgebrochenen Kopiervorgang vorhandene pbs_main.bak und pbs_test.tmp prüfen, bevor die Installation wiederholt wird.
