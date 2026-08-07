from tkinter import *
root = Tk()
scroll = Scrollbar(root)
scroll.pack(side = RIGHT, fill=Y )
mylist = Listbox(root, yscrollcommand=scroll.set)
for line in range(45):
    mylist.insert(END, "This is line number" + str(line))

mylist.pack( side = LEFT, fill=BOTH)
scroll.config( command=mylist.yview)
mainloop()