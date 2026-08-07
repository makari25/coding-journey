dict = { 'Name' : 'zara', 'Age' : '54', 'class' : '2.1'}
print(dict)
print ("dict['Name'] : ", dict['Name'])
print ("dict['Age'] : ", dict['Age'])
input()
#update
print ("update dictionary")
dict['Age']  = 45
dict['school'] = "JKUAT"
print("dict['Age'] : ", dict['Age'])
print("dict['school'] : ", dict['school'])
print ("after update:", dict)
input()
#delete
print ("deleting from dictionary")
dict = { 'Name' : 'zara', 'Age' : '54', 'class' : '2.1'}
print("initial directory", dict)
del dict['Name']
print("directory after removing entry")
dict.clear() # removes all
print("directory after clear")
del dict # entire dict is 

print("dict['Age'] : ", dict['Age'])
print("dict['school'] : ", dict['school'])