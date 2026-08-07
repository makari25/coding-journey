#open a file
fo = open("foo.txt","wb")
fo.write ("Welcome ")
fo.write(" to TutorialsPoint\n")
fo.write(" python is fucking great.\nyeah its great!!\n")
print ("Name of the file: ", fo.name)
print ("closed or not: ", fo.closed)
print ("opening mode: ", fo.mode)
#close opened file
fo.close()
print ("closed or not: ", fo.closed)
