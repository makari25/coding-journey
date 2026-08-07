from tkinter import *

top = Tk()
L1 = Label(top, text="User Name")
L1.pack(side  = LEFT)
E1 = Entry(top, bd =5)
E1.pack(side = RIGHT)
def getval(event):
    print('hello')
E1.bind('<Return>',getval)
top.mainloop()