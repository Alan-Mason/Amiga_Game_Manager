import sys,struct
c=open(sys.argv[1],'rb').read(); c+=b'\0'*(-len(c)%4); n=len(c)//4
P=lambda *a:struct.pack('>%dI'%len(a),*a)
open(sys.argv[2],'wb').write(P(0x3f3,0,1,0,0,n,0x3e9,n)+c+P(0x3f2))
