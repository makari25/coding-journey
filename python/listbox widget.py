from tkinter import *
import tkinter
top = Tk()
Lb1 = Listbox(top)
Lb1.insert(1, "python")
Lb1.insert(2, "perl")
Lb1.insert(3, "C")
Lb1.insert(4, "PHP")
Lb1.insert(5, "JSP")
Lb1.insert(6, "Ruby")

Lb1.pack()
E1=Entry(top,bd=5)
E1.pack()
def insertelement():
    Lb1.insert(4, E1.get())
def display():
    x=Lb1.curselection()
    i=(x[0])
    print(Lb1.get(i))
B1=Button(top, text="insert", command=insertelement)
B1.pack(side=LEFT)
B2=Button(top, text="display", command=display)
B2.pack(side=RIGHT)
top.mainloop()