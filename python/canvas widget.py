from tkinter import *
top = Tk()
top.title("Canvas")
C = Canvas(top, bg="blue", height=250, width=300)

coord = 10, 50, 240, 210
arc = C.create_arc(coord, start=0, extent=150, fill="red")
line = C.create_line(10,10,200,200,fill='white')
txt=C.create_text(100,200, text="Hello world", font=("Arial",20), fill="yellow")
C.pack()
top.mainloop()