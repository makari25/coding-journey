from tkinter import *

# Create main window
root = Tk()
root.geometry("400x500+100+100")
root.title("Combined UI")

# Frame with color buttons
frame = Frame(root)
frame.pack()

bottomframe = Frame(root)
bottomframe.pack(side=BOTTOM)

redbutton = Button(frame, text="Red", fg="red")
redbutton.pack(side=LEFT)

greenbutton = Button(frame, text="Brown", fg="brown")
greenbutton.pack(side=LEFT)

bluebutton = Button(frame, text="Blue", fg="blue")
bluebutton.pack(side=LEFT)

blackbutton = Button(frame, text="Black", fg="black")
blackbutton.pack(side=BOTTOM)

# Grid of buttons (6x6)
grid_frame = Frame(root)
grid_frame.pack(pady=10)
b = 0
for r in range(6):
    for c in range(6):
        b += 1
        Button(grid_frame, text=str(b), borderwidth=1, width=4).grid(row=r, column=c)

# Entry form for subjects and total
form_frame = Frame(root)
form_frame.pack(pady=10)

Label(form_frame, text="Physics").grid(row=0, column=0, sticky=W, padx=5, pady=5)
E1 = Entry(form_frame, bd=5)
E1.grid(row=0, column=1, pady=5)

Label(form_frame, text="Maths").grid(row=1, column=0, sticky=W, padx=5, pady=5)
E2 = Entry(form_frame, bd=5)
E2.grid(row=1, column=1, pady=5)

def add_scores():
    try:
        total = int(E1.get()) + int(E2.get())
        E3.delete(0, END)
        E3.insert(0, str(total))
    except ValueError:
        E3.delete(0, END)
        E3.insert(0, "Invalid input")

Button(form_frame, text="Add", command=add_scores).grid(row=2, column=0, columnspan=2, pady=10)

Label(form_frame, text="Total").grid(row=3, column=0, sticky=W, padx=5, pady=5)
E3 = Entry(form_frame, bd=5)
E3.grid(row=3, column=1, pady=5)

root.mainloop()
