tuple1, tuple2 =(123, 'xyz', 'zara'), (456, 'abc')
#len () function
print ("len() function")
print (tuple1, tuple2)
print ("First tuple length : ", len(tuple1))
print ("second tuple length : ", len(tuple2))
input()

#max () function
tuple1, tuple2 =('bio', 'maths', 'bio', 'chem'), (456, 700, 200)
print ("max() function")
print (tuple1, tuple2)
print ("max value in element tuple1 : ", max(tuple1))
print ("max value in element tuple2 : ", max(tuple2))
input()

#min () function
print ("min() function")
print (tuple1, tuple2)
print ("min value in element tuple1 : ", min(tuple1))
print ("min value in element tuple2 : ", min(tuple2))
input()

#tuple () function 
list1 = ['maths', 'chem', 'phy', 'bio']
print ("tuple() function")
print (list1)
tuple1=tuple(list1)
print ("tuple from list : ", tuple1)
print ("tuple from string: ", tuple("Bravo!!"))