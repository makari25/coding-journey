#define a function here.
def square(var):
    try:
        print (int(var)**2)
        return
    except ValueError as Argument:
        print("The argument does not contain numbers\n",Argument)

# call above func
square("10")
square('abc')