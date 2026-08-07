from tkinter import *
def sel():
    selection = "Value =" + str(var.get())
    label.config(text = selection)
root = Tk()
var = DoubleVar()
scale = Scale( root, from_=0, to=100, variable=var )
scale.pack(anchor=CENTER)
button = Button(root, text="Get scale value", command=sel)
button.pack(anchor=CENTER)

label = Label(root, text="value:")
label.pack()
root.mainloop()