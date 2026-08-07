# Function definition is here
def changeme ( mylist ):
    "this prints a passed list into this function"
    print(id(mylist))
    print("values inside the function before change: ", mylist)
    mylist[2]=50
    print ("value inside the function after change: ", mylist)
    return

# now you can call changetime function
mylist = [10,20,30]
print (id(mylist))
changeme(mylist)
print("values outside the function : ", mylist)