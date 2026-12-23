# Gleiche Fälle wie ../ui_test.go
from ui import UI, led_level, LOST
c = [0, 3, 0]
u = UI()
u.idle, u.duration = 30, 60
assert not u.state(0)['display']
u.press(0, c); assert (u.page, u.sub) == (0, -1)
u.press(1, c); assert u.page == 1
u.press(2, c, True); assert u.sub == 0
for t, s in [(3, 1), (4, 2), (5, 0)]:
    u.press(t, c); assert (u.page, u.sub) == (1, s)
u.press(6, c, True); assert (u.page, u.sub) == (1, -1)
u.press(7, c); assert u.page == 2
u.press(8, c, True); assert (u.page, u.sub) == (2, -1)
u.press(9, c); assert u.page == 0
assert not u.state(39)['display']
u.press(40, c); assert (u.page, u.sub) == (0, -1)
u.press(41, c, True); assert u.sub == -1
u.update(50, ['SMART'])
assert u.state(60)['buzzer'] and u.state(60)['display']
u.press(60, c, True); assert u.pending and not u.armed
u.press(61, c); assert u.armed
u.press(62, c); assert not u.pending and (u.page, u.sub) == (0, -1)
u.update(63, ['SMART']); assert not u.pending
u.update(64, ['SMART', 'ZFS']); u.press(65, c); assert u.armed
u.update(66, ['CPU']); assert not u.armed and u.pending == {'CPU', 'ZFS'}
u.press(67, c); u.update(127, []); assert not u.armed and u.pending
u.press(128, c); u.press(129, c); assert not u.pending
print('UI OK')

m = [["A", "a1", "a2", "a3", []], ["B", "b1", "b2", "b3", [["S1", "x", "y", "z"], ["S2", "", "", ""]]]]
c2 = [0, 2]
v = UI()
assert v.lines(0, 0, m, False) is None
v.press(0, c2)
l = v.lines(1, 1, m, False)
assert l == ["A" + " " * 28 + "1/2", "a1", "a2", "a3"] and len(l[0]) == 32
v.press(1, c2); assert v.lines(2, 2, m, False)[0] == "B >" + " " * 26 + "2/2"
v.press(2, c2, True); assert v.lines(3, 3, m, False) == ["S1" + " " * 25 + "2>1/2", "x", "y", "z"]
v.fit([0, 1]); assert v.sub == 0
v.fit([0, 0]); assert v.sub == -1
v.update(4, ["Pool fehlt zfs-hdd"])
l = v.lines(5, 5, m, False)
assert l[0].startswith("ALARM") and l[0].endswith("1/1 !1") and l[1] == "Pool fehlt zfs-hdd" and l[3] == "1: Anzeigen"
v.press(6, c2); assert v.lines(7, 7, m, False)[3] == "2: Quittieren"
v.press(8, c2)
assert v.lines(9, 9, m, False)[0].endswith("1/2 !1")
assert v.lines(9, 9, m, True)[0].startswith("PBS OFFLINE")
ok = UI(); ok.press(0, [0]); assert ok.lines(1, 1, [["ALARME", "OK", "", "", []]], False) == ["ALARME" + " " * 23 + "1/1", "OK"]
long = UI(); long.update(0, ["x" * 50]); assert len(long.lines(1, 3999, m, False)[1]) == 32
e = UI(); e.lang = "en"; e.update(0, ["ZFS"]); assert e.lines(1, 1, m, False)[3] == "1: Show"
e.press(2, c2); assert e.lines(3, 3, m, False)[3] == "2: Acknowledge"
e.press(4, c2); assert e.lines(5, 5, m, True)[1] == "Data outdated"
e.lang = "xx"; assert e.lines(5, 5, m, True)[1] == "Daten veraltet"
print('LINES OK')
assert led_level(0, True, True) == 1 and led_level(200, True, True) == 0
assert led_level(0, False, True) == 0 and led_level(2000, False, True) == 1 and 0 < led_level(1000, False, True) < 1
assert led_level(2000, False, False) == 0
print('LED OK')
h = UI(); h.duration = 60
h.update(0, [LOST]); h.hold(0, True)
for t in (100, 5000, 99999):
    h.update(t, [LOST]); h.hold(t, True); assert h.state(t)['buzzer'] and h.state(t)['display']
h.update(100000, []); h.hold(100000, False); assert not h.state(100000)['buzzer'] and h.pending
h2 = UI(); h2.update(0, [LOST]); h2.hold(0, True); h2.press(1, [0]); h2.press(2, [0])
h2.update(3, [LOST]); h2.hold(3, True); assert not h2.pending and not h2.state(100000)['buzzer']
print('HOLD OK')
