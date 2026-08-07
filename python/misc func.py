str="this is a string example...wow!!!"

print ("Length of the string: ", len(str))
sub='i'
print ("str.count('i') : ", str.count(sub))
sub='exam'
print ("str.count('exam', 10, 40) : ", str.count(sub,10,40))

print("Max character: " + max(str))
str = "www.tutorialspoint.com"
print("Min character: " + min(str))
str = "TUTORIALSPOINT"
print("Min character: " + min(str))

str1 = "this is a fucking string example"
str2 = "exam"
print (str1, str2, str1.index(str2))
print (str1, str2, str1.index(str2, 10))

str = "this is a fucking string example"
print ( str, "this",str.startswith( 'this' ))
print ( str, "this at 8",str.startswith( 'string', 8 ))
print ( str, "this 2-4",str.startswith( 'this', 2, 4 ))

suffix='!!'
print ("endswith", "!!")
print (str.endswith(suffix))
print (str.endswith(suffix,20))
print ("endswith", "exam")
suffix='exam'
print (str.endswith(suffix))
print (str.endswith(suffix, 0, 19))
