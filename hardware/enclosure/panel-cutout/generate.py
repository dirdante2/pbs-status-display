"""PBS V10 panel mount, 5 mm flange. Millimetres. Run with Python 3, numpy, manifold3d 4 and trimesh 5.
Coordinates from the left bottom of the original bay front, +Y towards USB, +Z upwards.
"""
from pathlib import Path
import sys
from functools import reduce
from operator import add
import numpy as np
from manifold3d import Manifold as M, Error
import trimesh

W,H,D = 101.6,25.4,40
OLED = [(x,z) for x in (24.6,96.6) for z in (4.95,20.45)]
SEAT = H-2
SNAPS = (20,32)
GAP = .30  # lateral guide clearance per side
ENGAGE = .35  # elastic displacement per side

MCU = [(x,y) for x in (9,38.5) for y in ((20,35.5) if x<20 else (18.5,35.5))]

def box(x,y,z,w,d,h):
    return M.cube((w,d,h)).translate((x,y,z))

def hole(x,y,z,r,h,axis='z',r2=-1):
    return M.cylinder(h,r,r2,96).rotate(dict(x=(0,90,0), y=(-90,0,0), z=(0,0,0))[axis]).translate((x,y,z))

def front():
    a=box(-5,0,-5,W+10,2,H+10)
    for x,z in OLED:
        a+=hole(x,1.9,z,2.4,1.1,'y')
        a-=hole(x,1,z,1.1,2.2,'y')
    a-=hole(12.6,-1,12.7,6.1,4,'y')
    # 1.6 x 45 deg, 0.4 straight land. Extend cutter beyond the front.
    bevel=M.hull_points([(63.41+i*(29.2-y),y,12.7+j*(10-y))
                         for y in (-.5,1.6) for i in (-1,1) for j in (-1,1)])
    return a-(bevel+box(35.81,1.5,4.3,55.2,1.5,16.8))

def tray(d):
    a=front()+box(0,2,0,W,d-2,2)
    for x in (0,99.6):
        a+=box(x,2,2,2,d-2,SEAT-2)
    return a

def body():
    a=tray(D)+box(2,D-2,2,97.6,2,SEAT-2)
    a-=(hole(88,37,12.7,2,4,'y')+box(86,37,12.7,4,4,12))
    for x in (-1,98.6):
        for y in (25,):
            a-=hole(x,y,12.7,1.5,4,'x')
    # Broad floor bridge with 3.5 x 4.5 opening running across the cable.
    a+=box(83,33,2,10,5,7)-box(82,34.5,1,12,4,5.5)
    for x,y in MCU:
        # Component-side clamps land at z=8.6; board rests at z=7 (5 mm above the floor).
        a+=hole(x,y,2,2.35,5)
        a+=box(11.5 if x<22 else 33.5,y-2,2,2.5,4,5)
        a-=hole(x,y,2.6,.85,5)
    # Two independent TO-220 tab seats, with the same pilot holes as the OLED.
    for y in (18,31):
        x=77
        a+=hole(x,y,2,2.4,5)
        a-=hole(x,y,5,1.1,2.2)
    # Four blind recesses, outside walls stay smooth.
    for y in SNAPS:
        for x in (1.25,W-2.25):
            a-=box(x,y-4.5,14.4,1,9,1.8)
    # Access to the lid edge, above and to the side of the USB outlet.
    a-=box(15,D-2.2,21.4,14,2.4,3)
    return a

def left_clip(y):
    # 8 mm wide beam, 1.2 thick. Both ramps are printable lid face down.
    x=2+GAP
    stem=box(x,y-4,14.4,1.2,8,SEAT-14.4)
    ramp=M.hull_points([(u,v,z) for v in (y-4,y+4)
                         for u,z in [(x,14.6),(2-ENGAGE,15.5),
                                     (2-ENGAGE,15.7),(x,16.35)]])
    return stem+ramp

def cover():
    # Plate rests on side and rear walls. The 2 mm faceplate remains exposed.
    a=box(0,2,SEAT,W,D-2,2)
    for y in (17,20,23,26,29):
        a-=box(42,y-.75,23,12,1.5,3)
    # Guide frame starts behind the OLED, clear of the upper mounting screws.
    left=2+GAP
    span=W-2*left
    length=D-2-GAP-12
    rim=box(left,12,SEAT-2.6,span,length,2.6)
    rim-=box(left+1.4,13.4,SEAT-3,span-2.8,length-2.8,4)
    for y in SNAPS:
        for x in (1,W-5):
            rim-=box(x,y-5,20,4,10,5)
        tab=left_clip(y)
        a+=tab
        a+=tab.mirror((1,0,0)).translate((W,0,0))
    # Sliding tongue closes the U slot. Clearance 0.3 per side, R2.1 above cable.
    tongue=box(86.3,38.3,12.7,3.4,1.4,10.8)-hole(88,37,12.7,2.1,4,'y')
    return a+rim+tongue

def clamp():
    return (box(-2.4,-2.2,0,7.2,4.4,1.8)+hole(0,0,-1.6,2.1,1.6))-hole(0,0,-2,1.15,5)

def save(folder,name,solid,extent,n):
    assert solid.status()==Error.NoError
    m=solid.to_mesh()
    t=trimesh.Trimesh(m.vert_properties[:,:3],m.tri_verts,process=False)
    path=folder/(name+'.stl')
    t.export(path)
    t=trimesh.load_mesh(path)
    assert t.is_volume and t.is_watertight and t.is_winding_consistent
    assert t.nondegenerate_faces(height=1e-6).all() and t.unique_faces().all()
    assert np.allclose(t.extents,extent,atol=.0001)
    parts=t.split(only_watertight=False)
    assert len(parts)==n and all(p.is_volume and abs(p.bounds[0,2])<1e-5 for p in parts)
    assert abs(t.volume-solid.volume())<.05
    print(name,len(t.faces),np.round(t.extents,3),round(t.volume/1000,3),'cm3',len(parts),'shells')

def build(folder):
    folder.mkdir(exist_ok=True,parents=True)
    b=body()
    cap=cover()
    c=clamp()
    # Match the front sample to the first 15 mm.
    section=b ^ box(-6,-1,-6,114,16,38)
    test=section
    board=box(12,18,7,23.5,18,1.6)
    glass=box(33.16,2,3.2,60.5,1,19)
    oled=box(22.85,3,3.025,75.5,1.6,19.35)
    for obj in [cap,board,glass,oled,(hole(88,37,12.7,2,4,'y')+box(86,37,12.7,4,4,12))]:
        assert abs((b ^ obj).volume())<1e-5
    button=hole(12.6,2,12.7,7.7,15,'y')
    for obj in [glass,oled,button,board,box(42,8,2,20,7,10)]:
        assert abs((cap ^ obj).volume())<1e-5
    lid_height=H-cap.bounding_box()[2]
    assert 11.4 < lid_height < 11.6
    # Verify a full 4 mm passage and clearance when lowering the lid.
    gauge4=hole(88,37,12.7,2,4,'y')
    assert abs((gauge4 ^ (b+cap)).volume()) < 1e-5
    for dz in (0,1,3,7,10,12):
        moving=cap.translate((0,0,dz)) ^ box(84,36,9,8,5,32)
        assert abs((moving ^ (b+gauge4)).volume()) < 1e-5
    assert abs((b ^ box(-1,2.001,SEAT+.001,104,100,3)).volume())<1e-6
    for y in SNAPS:
        clip=left_clip(y)
        assert abs((clip ^ b).volume())<1e-6
        assert (clip.translate((0,0,2)) ^ b).volume()>0
        assert abs((clip.translate((ENGAGE+.01,0,2)) ^ b).volume())<1e-6
    # From the front, +X is right. USB points towards the right-hand OLED header.
    plug=box(35.5,21.5,6.6,20,11,8)
    pins=box(91,4.6,4.6,2,7.4,16.2)
    # 3 mm cable, schematic routing. Check the sweep.
    cable=hole(88,38,12.7,1.5,10,'y')
    # Thin cable passes above the second transistor, then over the tie bridge.
    for points in ([(55.5,27,10.6),(65,27,13.5),(70,14,16),(78,16,16)],
                   [(78,16,16),(88,18,16),(88,28,12.7),(88,38,12.7)]):
        for t in np.linspace(0,1,44):
            u=1-t
            xyz=np.array([u**3,3*t*u*u,3*t*t*u,t**3]) @ points
            cable+=M.sphere(1.5,16).translate(tuple(xyz))
    tie=box(81,34.6,2.1,18,3.3,4.3)
    assert abs((button ^ (board+b)).volume())<1e-5
    for obj in [plug,pins,cable,tie]:
        assert abs((obj ^ (b+cap+board+button)).volume()) < 1e-5
    for x,y in MCU:
        placed=c.rotate((0,0,0 if x<22 else 180)).translate((x,y,8.6))
        assert abs((placed ^ (board+b+button+plug+cap)).volume())<1e-5
    # Check conservative TO-220 bodies with leads towards the controller and screw heads.
    occupied=b+cap+button+oled+board+plug+pins+cable+tie
    for x,y in MCU:
        occupied+=c.rotate((0,0,0 if x<22 else 180)).translate((x,y,8.6))
    for y in (18,31):
        x=77
        part=box(x-13,y-5.3,7,16.5,10.6,4.8)
        part+=hole(x,y,8.3,2.7,2.5)
        for offset in (-2.54,0,2.54):
            part+=box(x-20,y+offset-.5,8,8,1,1)
        assert abs((occupied ^ part).volume())<1e-5
        occupied+=part
    # Both parts stand on the broad faceplate. The tray needs support on overhangs.
    assert np.allclose(b.bounding_box(),(-5,0,-5,W+5,D,H+5))
    assert np.allclose((b ^ box(-6,2.001,-6,114,99,38)).bounding_box(),(0,2.001,0,W,D,SEAT))
    # Verify a centered 102.2 x 26 opening with 0.3 clearance per edge.
    panel=box(-15,2,-15,W+30,4,H+30)-box(-.3,1,-.3,W+.6,6,H+.6)
    assert abs((panel ^ (cap+b)).volume()) < 1e-5
    tray_print=b.rotate((90,0,0)).translate((5,H+5,0))
    sample=test.rotate((90,0,0)).translate((5,H+5,0))
    lid=cap.rotate((180,0,0)).translate((0,D,H))
    # Cross-section with a pair of opposed clips and the mating sidewalls.
    lower=(b ^ box(-1,26,-1,104,12,30)).translate((0,-26,0))
    lower-=box(2,-1,2,W-4,14,24)
    upper=(lid ^ box(-1,D-38,-1,104,12,30)).translate((0,18-(D-38),0))
    gauge=lower+upper
    tabs=reduce(add,[c.rotate((180,0,0)).translate((2.4+11*i,2.2,1.8)) for i in range(4)])
    strip=(lid ^ box(-1,25,-1,104,14,15)).translate((0,-25,0))
    kit=reduce(add,[tray_print,lid.translate((0,42,0)),tabs.translate((0,86,0))])
    save(folder,'lid-test',strip,(W,13,4.6),1)
    save(folder,'front-test',sample,(W+10,H+10,15),1)
    save(folder,'body',tray_print,(W+10,H+10,D),1)
    save(folder,'lid',lid,(W,38,lid_height),1)
    save(folder,'clamps',tabs,(40.2,4.4,3.4),4)
    save(folder,'full-kit',kit,(111.6,90.4,D),6)
    save(folder,"snap-test",gauge,(W,30,SEAT),2)

if __name__=='__main__':
    build(Path(sys.argv[1]) if len(sys.argv)>1 else Path(__file__).parent)


