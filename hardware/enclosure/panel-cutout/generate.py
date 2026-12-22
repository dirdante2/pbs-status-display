"""PBS V6 panel mount, 5 mm flange. Millimetres. Run with Python 3, numpy, manifold3d 4 and trimesh 5.
Coordinates from the left bottom of the original bay front, +Y towards USB, +Z upwards.
"""
from pathlib import Path
import sys
from functools import reduce
from operator import add
import numpy as np
from manifold3d import Manifold as M, Error
import trimesh

W,H,D = 101.6,25.4,100
OLED = [(x,z) for x in (5,77) for z in (4.95,20.45)]
SEAT = H-2
SNAPS = (36,74)
GAP = .30  # lateral guide clearance per side
ENGAGE = .35  # elastic displacement per side

MCU = [(x,y) for x in (38.8,62.8) for y in (47,62)]

def box(x,y,z,w,d,h):
    return M.cube((w,d,h)).translate((x,y,z))

def hole(x,y,z,r,h,axis='z',r2=-1):
    return M.cylinder(h,r,r2,96).rotate(dict(x=(0,90,0), y=(-90,0,0), z=(0,0,0))[axis]).translate((x,y,z))

def front():
    a=box(-5,0,-5,W+10,2,H+10)
    for x,z in OLED:
        a+=hole(x,1.9,z,2.4,1.1,'y')
        a-=hole(x,1,z,1.1,2.2,'y')
    a-=hole(89,-1,12.7,6.1,4,'y')
    # 1.6 x 45 deg, 0.4 straight land. Extend cutter beyond the front.
    bevel=M.hull_points([(38.19+i*(29.2-y),y,12.7+j*(10-y))
                         for y in (-.5,1.6) for i in (-1,1) for j in (-1,1)])
    return a-(bevel+box(10.59,1.5,4.3,55.2,1.5,16.8))

def tray(d):
    a=front()+box(0,2,0,W,d-2,2)
    for x in (0,99.6):
        a+=box(x,2,2,2,d-2,SEAT-2)
    return a

def body():
    a=tray(D)+box(2,98,2,97.6,2,SEAT-2)
    a-=box(44.8,97,8.7,12,4,8)
    for x in (-1,98.6):
        for y in (25,85):
            a-=hole(x,y,12.7,1.5,4,'x')
    for x in (40,61.6):
        a+=box(x-2,84,2,4,10,6)-box(x-3,86,1,6,6,5)
    for x,y in MCU:
        # Component-side clamps land at z=8.6; board rests at z=7.
        a+=hole(x,y,2,2.8,6.6)
        a+=box(41.3 if x<50 else 57.8,y-2,2,2.5,4,5)
        a-=hole(x,y,3.2,.85,6)
    # Four blind recesses, outside walls stay smooth.
    for y in SNAPS:
        for x in (1.25,W-2.25):
            a-=box(x,y-4.5,14.4,1,9,1.8)
    # Access to the lid edge, above and to the side of the USB outlet.
    a-=box(15,97.8,21.4,14,2.4,3)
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
    for y in (57,60,63,66,69):
        a-=box(70,y-.75,23,12,1.5,3)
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
    return a+rim

def clamp():
    return box(-2.4,-2.2,0,7.2,4.4,1.8)-hole(0,0,-1,1.15,4)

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
    test=tray(15)
    cap=cover()
    c=clamp()
    # Entire first 15 mm must match, even the bore bottoms.
    section=b ^ box(-6,-1,-6,114,16,38)
    assert abs((section-test).volume())+abs((test-section).volume())<.00001
    board=box(41.8,42,7,18,23.5,1.6)
    glass=box(7.94,2,3.2,60.5,1,19)
    oled=box(3.25,3,3.025,75.5,1.6,19.35)
    for obj in [cap,board,glass,oled,box(44.8,97,8.7,12,4,8)]:
        assert abs((b ^ obj).volume())<1e-5
    button=hole(89,2,12.7,7.7,15,'y')
    for obj in [glass,oled,button,board,box(70,57,2,12,12,10)]:
        assert abs((cap ^ obj).volume())<1e-5
    assert np.allclose(cap.bounding_box(), (0,2,14.4,W,D,H))
    assert abs((b ^ box(-1,2.001,SEAT+.001,104,100,3)).volume())<1e-6
    for y in SNAPS:
        clip=left_clip(y)
        assert abs((clip ^ b).volume())<1e-6
        assert (clip.translate((0,0,2)) ^ b).volume()>0
        assert abs((clip.translate((ENGAGE+.01,0,2)) ^ b).volume())<1e-6
    for x,y in MCU:
        placed=c.rotate((0,0,0 if x<50 else 180)).translate((x,y,8.6))
        assert abs((placed ^ (board+b)).volume())<1e-5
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
    lower=(b ^ box(-1,27,-1,104,18,30)).translate((0,-27,0))
    upper=(lid ^ box(-1,D-45,-1,104,18,30)).translate((0,24-(D-45),0))
    gauge=lower+upper
    tabs=reduce(add,[c.translate((2.4+11*i,2.2,0)) for i in range(4)])
    strip=(lid ^ box(-1,85,-1,104,14,15)).translate((0,-85,0))
    kit=reduce(add,[tray_print,lid.translate((0,42,0)),tabs.translate((0,146,0))])
    save(folder,'lid-test',strip,(W,13,4.6),1)
    save(folder,'front-test',sample,(W+10,H+10,15),1)
    save(folder,'body',tray_print,(W+10,H+10,D),1)
    save(folder,'lid',lid,(W,98,11),1)
    save(folder,'clamps',tabs,(40.2,4.4,1.8),4)
    save(folder,'full-kit',kit,(111.6,150.4,D),6)
    save(folder,"snap-test",gauge,(W,42,SEAT),2)

if __name__=='__main__':
    build(Path(sys.argv[1]) if len(sys.argv)>1 else Path(__file__).parent)


