for letter in 'python': #first sample
    print('Current letter :', letter) 
 

fruits = ['banana', 'apple', 'mango']
for fruit in fruits: #second sample
    print('Current fruit :', fruit)

for num in range(5):
    print(num)
print ("range(start,stop)")
for num in range(1,5):
    print (num)
print ("range(start, stop, step)")
for num in range (1,6,3):
    print (num)


dict={'011':'Oklahoma','022':'lapd','033':'lcpd'}
for key in dict:
    print (dict[key])


for key, value in dict.items():
    print (key,value)
    
for val in dict.values():
    print (val)

for key in dict.keys():
    print (key)

print ("Good Bye!")
