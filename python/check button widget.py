from tkinter import *
import tkinter
top = Tk()
CheckVar1 = IntVar()
CheckVar2 = IntVar()
C1 = Checkbutton(top, text = "Music", variable= CheckVar1, \
                 onvalue= 1, offvalue=  0, height=5, \
                 width= 20)
C2 = Checkbutton(top, text = "Video", variable= CheckVar2, \
                 onvalue= 1, offvalue=  0, height=5, \
                 width= 20)
def chkstate():
    print(CheckVar1.get())
    print(CheckVar2.get())
B=Button(top, text="ok", command=chkstate)
C1.pack()
C2.pack()
B.pack()
top.mainloop()