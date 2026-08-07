# function definition is here
def printinfo ( name, age ):
    "this is a passed info into this function"
    print ("Name: ", name)
    print ("Age: ", age)
    return
printinfo("xyz",20)
printinfo( age=50, name="miki")

def printinfo ( arg1,*vartuple ):
    "this prints a variable passed arguments"
    print ("Output is: ")
    print (arg1)
    for var in vartuple:
        print(var)
    return
printinfo(10)
printinfo( 70,60,50)