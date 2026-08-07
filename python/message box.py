from tkinter import *

from tkinter import messagebox
top = Tk()
top.geometry("100x100")
def hello():
    messagebox.showinfo("Say hello", "Hello World")
    x=messagebox.askretrycancel("message box","do you want to continue?")
    print(x)
B1 = Button(top, text = "show msg", command= hello)
B1.place(x=40,y=40)
top.mainloop()